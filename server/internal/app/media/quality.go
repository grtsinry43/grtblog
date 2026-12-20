package media

import (
	"bytes"
	"image"
	"math"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/webp"
)

const (
	qualityEvalMaxSide = 1600
	ssimBlockSize      = 8
	ssimC1             = (0.01 * 255.0) * (0.01 * 255.0)
	ssimC2             = (0.03 * 255.0) * (0.03 * 255.0)
	losslessPSNRCap    = 99.9
)

// computeImageQuality 计算原图与压缩后图像的亮度通道 PSNR (dB) 与窗口 SSIM (0~1)。
// 若压缩过程发生了降分辨率，会将压缩图还原至评估尺寸后再对比，真实反映清晰度损失。
func computeImageQuality(orig image.Image, compressedBytes []byte, lossless bool) (psnr float64, ssim float64) {
	if lossless {
		return losslessPSNRCap, 1.0
	}
	if orig == nil || len(compressedBytes) == 0 {
		return 0, 0
	}

	comp, err := decodeCompressedBytes(compressedBytes)
	if err != nil || comp == nil {
		return 0, 0
	}

	ob := orig.Bounds()
	origW, origH := ob.Dx(), ob.Dy()
	if origW <= 0 || origH <= 0 {
		return 0, 0
	}

	// 将超大原图限制在评估上限（1600px）内，兼顾速度与缩边损耗可见性。
	refImg := orig
	evalW, evalH := origW, origH
	if max(origW, origH) > qualityEvalMaxSide {
		refImg = imaging.Fit(orig, qualityEvalMaxSide, qualityEvalMaxSide, imaging.Lanczos)
		rb := refImg.Bounds()
		evalW, evalH = rb.Dx(), rb.Dy()
	}

	cmpImg := comp
	cb := comp.Bounds()
	if cb.Dx() != evalW || cb.Dy() != evalH {
		cmpImg = imaging.Resize(comp, evalW, evalH, imaging.Lanczos)
	}

	lumaA := imageToLuma(refImg, evalW, evalH)
	lumaB := imageToLuma(cmpImg, evalW, evalH)
	if len(lumaA) == 0 || len(lumaA) != len(lumaB) {
		return 0, 0
	}

	// PSNR
	var mseSum float64
	for i := range lumaA {
		diff := lumaA[i] - lumaB[i]
		mseSum += diff * diff
	}
	mse := mseSum / float64(len(lumaA))
	if mse <= 1e-9 {
		psnr = losslessPSNRCap
	} else {
		psnr = 10.0 * math.Log10((255.0*255.0)/mse)
		if psnr > losslessPSNRCap {
			psnr = losslessPSNRCap
		}
		if psnr < 0 {
			psnr = 0
		}
	}

	// 8x8 分块 SSIM
	ssim = computeBlockSSIM(lumaA, lumaB, evalW, evalH)
	psnr = math.Round(psnr*100) / 100
	ssim = math.Round(ssim*10000) / 10000
	return psnr, ssim
}

func decodeCompressedBytes(data []byte) (image.Image, error) {
	if img, err := webp.Decode(bytes.NewReader(data)); err == nil {
		return img, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

func imageToLuma(img image.Image, w, h int) []float64 {
	b := img.Bounds()
	out := make([]float64, w*h)
	idx := 0
	for y := 0; y < h; y++ {
		sy := b.Min.Y + y
		for x := 0; x < w; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, sy).RGBA()
			rf := float64(r >> 8)
			gf := float64(g >> 8)
			bf := float64(bl >> 8)
			out[idx] = 0.299*rf + 0.587*gf + 0.114*bf
			idx++
		}
	}
	return out
}

func computeBlockSSIM(a, b []float64, w, h int) float64 {
	if w < ssimBlockSize || h < ssimBlockSize {
		return singleWindowSSIM(a, b)
	}

	var total float64
	var blocks int
	for by := 0; by+ssimBlockSize <= h; by += ssimBlockSize {
		for bx := 0; bx+ssimBlockSize <= w; bx += ssimBlockSize {
			var sumA, sumB float64
			const n = float64(ssimBlockSize * ssimBlockSize)
			for dy := 0; dy < ssimBlockSize; dy++ {
				row := (by+dy)*w + bx
				for dx := 0; dx < ssimBlockSize; dx++ {
					sumA += a[row+dx]
					sumB += b[row+dx]
				}
			}
			meanA := sumA / n
			meanB := sumB / n

			var varA, varB, cov float64
			for dy := 0; dy < ssimBlockSize; dy++ {
				row := (by+dy)*w + bx
				for dx := 0; dx < ssimBlockSize; dx++ {
					da := a[row+dx] - meanA
					db := b[row+dx] - meanB
					varA += da * da
					varB += db * db
					cov += da * db
				}
			}
			varA /= n
			varB /= n
			cov /= n

			num := (2*meanA*meanB + ssimC1) * (2*cov + ssimC2)
			den := (meanA*meanA + meanB*meanB + ssimC1) * (varA + varB + ssimC2)
			if den > 0 {
				val := num / den
				if val < 0 {
					val = 0
				} else if val > 1 {
					val = 1
				}
				total += val
				blocks++
			}
		}
	}
	if blocks == 0 {
		return 1.0
	}
	return total / float64(blocks)
}

func singleWindowSSIM(a, b []float64) float64 {
	if len(a) == 0 {
		return 1.0
	}
	n := float64(len(a))
	var sumA, sumB float64
	for i := range a {
		sumA += a[i]
		sumB += b[i]
	}
	meanA, meanB := sumA/n, sumB/n
	var varA, varB, cov float64
	for i := range a {
		da := a[i] - meanA
		db := b[i] - meanB
		varA += da * da
		varB += db * db
		cov += da * db
	}
	varA /= n
	varB /= n
	cov /= n
	den := (meanA*meanA + meanB*meanB + ssimC1) * (varA + varB + ssimC2)
	if den <= 0 {
		return 1.0
	}
	val := ((2*meanA*meanB + ssimC1) * (2*cov + ssimC2)) / den
	return math.Max(0, math.Min(1, val))
}
