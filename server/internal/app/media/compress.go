package media

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/gen2brain/webp"
	_ "golang.org/x/image/webp"

	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

const (
	defaultWebPMethod = 4
	minTargetBytes    = 10 * 1024 // 10 KB 下限，避免极端参数导致无限缩放
)

// CompressOptions 控制图片压缩目标与格式策略。
type CompressOptions struct {
	TargetSizeBytes int64
	ConvertToWebP   bool
}

// encodedImageResult 表示单次压缩编码的输出。
type encodedImageResult struct {
	Data           []byte
	Format         string // "webp" | "png" | "jpeg"
	ContentType    string
	Lossless       bool
	Quality        int // 有损压缩质量档位（0 表示无损或 PNG 压缩）
	ReachedTarget  bool
	OriginalWidth  int
	OriginalHeight int
	Width          int
	Height         int
	PSNR           float64
	SSIM           float64
	Skipped        bool
	SkipReason     string
}

var (
	lossyQualitySteps   = []int{62, 68, 74, 80, 86, 92}
	resizedQualitySteps = []int{45, 55, 65, 75, 85}
	resizeMaxDimensions = []int{2560, 1920, 1600, 1280, 960, 720, 560, 420}
)

// isUnsupportedCompressExt 判断是否为应跳过压缩的图片扩展名（动图 / 矢量图）。
func isUnsupportedCompressExt(path string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".gif", ".svg", ".ico", ".avif", ".heic", ".heif":
		return true
	default:
		return false
	}
}

// isDecodableImageExt 判断是否为常见可解码光栅图片扩展名。
func isDecodableImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(strings.TrimSpace(path))) {
	case ".jpg", ".jpeg", ".png", ".webp", ".bmp", ".tif", ".tiff":
		return true
	default:
		return false
	}
}

func decodeImageForProcessing(diskPath string) (image.Image, string, error) {
	ext := strings.ToLower(filepath.Ext(diskPath))
	if ext == ".webp" {
		f, err := os.Open(diskPath)
		if err != nil {
			return nil, "", err
		}
		defer f.Close()
		img, err := webp.Decode(f, webp.Options{AutoRotate: true})
		if err == nil {
			return img, "webp", nil
		}
		// Fallback to stdlib/x/image decoder if needed.
		if _, seekErr := f.Seek(0, 0); seekErr == nil {
			if fallback, format, decErr := image.Decode(f); decErr == nil {
				return fallback, format, nil
			}
		}
		return nil, "", err
	}

	// imaging.Open handles JPEG/PNG/GIF/TIFF/BMP and applies EXIF AutoOrientation.
	img, err := imaging.Open(diskPath, imaging.AutoOrientation(true))
	if err == nil {
		format := strings.TrimPrefix(ext, ".")
		if format == "jpg" {
			format = "jpeg"
		}
		return img, format, nil
	}

	// Fallback to image.Decode for files whose actual content differs from extension.
	f, openErr := os.Open(diskPath)
	if openErr != nil {
		return nil, "", openErr
	}
	defer f.Close()
	decoded, format, decErr := image.Decode(f)
	if decErr != nil {
		return nil, "", err
	}
	return decoded, format, nil
}

func compressImageFile(diskPath string, opts CompressOptions) (*encodedImageResult, error) {
	if isUnsupportedCompressExt(diskPath) {
		return nil, domainmedia.ErrUnsupportedImageFormat
	}

	targetBytes := opts.TargetSizeBytes
	if targetBytes <= 0 {
		return nil, domainmedia.ErrInvalidTargetSize
	}
	if targetBytes < minTargetBytes {
		targetBytes = minTargetBytes
	}

	info, err := os.Stat(diskPath)
	if err != nil {
		return nil, err
	}
	originalSize := info.Size()

	src, srcFormat, err := decodeImageForProcessing(diskPath)
	if err != nil {
		return nil, fmt.Errorf("解码图片失败: %w", err)
	}

	var res *encodedImageResult
	if opts.ConvertToWebP || srcFormat == "webp" {
		res, err = compressToWebP(src, originalSize, targetBytes)
	} else {
		res, err = compressKeepFormat(src, srcFormat, originalSize, targetBytes)
	}
	if err != nil {
		return nil, err
	}

	origBounds := src.Bounds()
	res.OriginalWidth = origBounds.Dx()
	res.OriginalHeight = origBounds.Dy()
	if res.Skipped {
		res.Width = origBounds.Dx()
		res.Height = origBounds.Dy()
		return res, nil
	}

	res.ContentType = contentTypeForFormat(res.Format)
	res.PSNR, res.SSIM = computeImageQuality(src, res.Data, res.Lossless)
	return res, nil
}

func contentTypeForFormat(format string) string {
	switch format {
	case "webp":
		return "image/webp"
	case "png":
		return "image/png"
	case "jpeg":
		return "image/jpeg"
	default:
		return "application/octet-stream"
	}
}

func compressToWebP(src image.Image, originalSize int64, targetBytes int64) (*encodedImageResult, error) {
	bounds := src.Bounds()
	var best *encodedImageResult
	consider := func(data []byte, lossless bool, quality int, img image.Image) {
		if len(data) == 0 {
			return
		}
		b := img.Bounds()
		if best == nil || len(data) < len(best.Data) {
			best = &encodedImageResult{
				Data:          data,
				Format:        "webp",
				Lossless:      lossless,
				Quality:       quality,
				ReachedTarget: int64(len(data)) <= targetBytes,
				Width:         b.Dx(),
				Height:        b.Dy(),
			}
		}
	}

	// 1. 优先尝试无损 WebP（VP8L）
	if losslessData, err := encodeWebP(src, webp.Options{
		Lossless: true,
		Method:   defaultWebPMethod,
	}); err == nil {
		consider(losslessData, true, 0, src)
		if int64(len(losslessData)) <= targetBytes {
			return finalizeCompressionCandidate(best, originalSize), nil
		}
	}

	// 2. 高质量有损 WebP 二分搜索最高画质
	if data, quality, ok, err := searchBestQualityWebP(src, lossyQualitySteps, targetBytes, func(candidate []byte, q int) {
		consider(candidate, false, q, src)
	}); err == nil && ok {
		return finalizeCompressionCandidate(&encodedImageResult{
			Data:          data,
			Format:        "webp",
			Lossless:      false,
			Quality:       quality,
			ReachedTarget: true,
			Width:         bounds.Dx(),
			Height:        bounds.Dy(),
		}, originalSize), nil
	}

	// 3. 阶梯等比缩放 + 有损 WebP 质量搜索
	currentMax := max(bounds.Dx(), bounds.Dy())
	for _, dim := range buildResizeSteps(currentMax) {
		resized := imaging.Fit(src, dim, dim, imaging.Lanczos)
		rb := resized.Bounds()
		data, quality, ok, err := searchBestQualityWebP(resized, resizedQualitySteps, targetBytes, func(candidate []byte, q int) {
			consider(candidate, false, q, resized)
		})
		if err != nil {
			continue
		}
		if ok {
			return finalizeCompressionCandidate(&encodedImageResult{
				Data:          data,
				Format:        "webp",
				Lossless:      false,
				Quality:       quality,
				ReachedTarget: true,
				Width:         rb.Dx(),
				Height:        rb.Dy(),
			}, originalSize), nil
		}
	}

	if best == nil {
		return nil, fmt.Errorf("WebP 编码失败，未生成有效结果")
	}
	return finalizeCompressionCandidate(best, originalSize), nil
}

func compressKeepFormat(src image.Image, format string, originalSize int64, targetBytes int64) (*encodedImageResult, error) {
	bounds := src.Bounds()
	var best *encodedImageResult
	consider := func(data []byte, outFormat string, lossless bool, quality int, img image.Image) {
		if len(data) == 0 {
			return
		}
		b := img.Bounds()
		if best == nil || len(data) < len(best.Data) {
			best = &encodedImageResult{
				Data:          data,
				Format:        outFormat,
				Lossless:      lossless,
				Quality:       quality,
				ReachedTarget: int64(len(data)) <= targetBytes,
				Width:         b.Dx(),
				Height:        b.Dy(),
			}
		}
	}

	switch format {
	case "png":
		if data, err := encodePNG(src); err == nil {
			consider(data, "png", true, 0, src)
			if int64(len(data)) <= targetBytes {
				return finalizeCompressionCandidate(best, originalSize), nil
			}
		}
		currentMax := max(bounds.Dx(), bounds.Dy())
		for _, dim := range buildResizeSteps(currentMax) {
			resized := imaging.Fit(src, dim, dim, imaging.Lanczos)
			if data, err := encodePNG(resized); err == nil {
				consider(data, "png", false, 0, resized)
				if int64(len(data)) <= targetBytes {
					return finalizeCompressionCandidate(best, originalSize), nil
				}
			}
		}
	default:
		if data, quality, ok, err := searchBestQualityJPEG(src, lossyQualitySteps, targetBytes, func(candidate []byte, q int) {
			consider(candidate, "jpeg", false, q, src)
		}); err == nil && ok {
			return finalizeCompressionCandidate(&encodedImageResult{
				Data:          data,
				Format:        "jpeg",
				Lossless:      false,
				Quality:       quality,
				ReachedTarget: true,
				Width:         bounds.Dx(),
				Height:        bounds.Dy(),
			}, originalSize), nil
		}
		currentMax := max(bounds.Dx(), bounds.Dy())
		for _, dim := range buildResizeSteps(currentMax) {
			resized := imaging.Fit(src, dim, dim, imaging.Lanczos)
			rb := resized.Bounds()
			if data, quality, ok, err := searchBestQualityJPEG(resized, resizedQualitySteps, targetBytes, func(candidate []byte, q int) {
				consider(candidate, "jpeg", false, q, resized)
			}); err == nil && ok {
				return finalizeCompressionCandidate(&encodedImageResult{
					Data:          data,
					Format:        "jpeg",
					Lossless:      false,
					Quality:       quality,
					ReachedTarget: true,
					Width:         rb.Dx(),
					Height:        rb.Dy(),
				}, originalSize), nil
			}
		}
	}

	if best == nil {
		return nil, fmt.Errorf("图片编码失败，未生成有效结果")
	}
	return finalizeCompressionCandidate(best, originalSize), nil
}

func finalizeCompressionCandidate(candidate *encodedImageResult, originalSize int64) *encodedImageResult {
	if candidate == nil || int64(len(candidate.Data)) >= originalSize {
		return &encodedImageResult{
			Skipped:    true,
			SkipReason: "压缩后体积未小于原图，已保留原文件",
		}
	}
	return candidate
}

// searchBestQualityWebP 在升序质量数组中二分搜索不超过 targetBytes 的最高质量。
func searchBestQualityWebP(img image.Image, qualities []int, targetBytes int64, onCandidate func([]byte, int)) ([]byte, int, bool, error) {
	lo, hi := 0, len(qualities)-1
	var bestFit []byte
	var bestQuality int
	var lastErr error

	for lo <= hi {
		mid := lo + (hi-lo)/2
		q := qualities[mid]
		data, err := encodeWebP(img, webp.Options{
			Quality: q,
			Method:  defaultWebPMethod,
		})
		if err != nil {
			lastErr = err
			hi = mid - 1
			continue
		}
		if onCandidate != nil {
			onCandidate(data, q)
		}
		if int64(len(data)) <= targetBytes {
			bestFit = data
			bestQuality = q
			lo = mid + 1 // 尝试更高质量
		} else {
			hi = mid - 1 // 降低质量
		}
	}

	if bestFit != nil {
		return bestFit, bestQuality, true, nil
	}
	return nil, 0, false, lastErr
}

func searchBestQualityJPEG(img image.Image, qualities []int, targetBytes int64, onCandidate func([]byte, int)) ([]byte, int, bool, error) {
	lo, hi := 0, len(qualities)-1
	var bestFit []byte
	var bestQuality int
	var lastErr error

	for lo <= hi {
		mid := lo + (hi-lo)/2
		q := qualities[mid]
		data, err := encodeJPEG(img, q)
		if err != nil {
			lastErr = err
			hi = mid - 1
			continue
		}
		if onCandidate != nil {
			onCandidate(data, q)
		}
		if int64(len(data)) <= targetBytes {
			bestFit = data
			bestQuality = q
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	if bestFit != nil {
		return bestFit, bestQuality, true, nil
	}
	return nil, 0, false, lastErr
}

func buildResizeSteps(currentMax int) []int {
	if currentMax <= 0 {
		return nil
	}
	steps := make([]int, 0, len(resizeMaxDimensions)+2)
	for _, dim := range resizeMaxDimensions {
		if dim < currentMax {
			steps = append(steps, dim)
		}
	}
	if len(steps) == 0 && currentMax > 320 {
		next := currentMax * 3 / 4
		if next >= 320 {
			steps = append(steps, next)
		}
		next2 := next * 3 / 4
		if next2 >= 240 && next2 < next {
			steps = append(steps, next2)
		}
	}
	return steps
}

func encodeWebP(img image.Image, opts webp.Options) ([]byte, error) {
	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, opts); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := &png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
