package media

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

type stubRefReplacer struct {
	calls []struct {
		oldURL string
		newURL string
	}
	result *domainmedia.ReferenceReplaceResult
	err    error
}

func (s *stubRefReplacer) ReplaceURLReferences(_ context.Context, oldURL string, newURL string) (*domainmedia.ReferenceReplaceResult, error) {
	s.calls = append(s.calls, struct {
		oldURL string
		newURL string
	}{oldURL: oldURL, newURL: newURL})
	if s.err != nil {
		return nil, s.err
	}
	if s.result != nil {
		return s.result, nil
	}
	return &domainmedia.ReferenceReplaceResult{}, nil
}

func writeGradientPNG(t *testing.T, path string, w, h int) int64 {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", path, err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x * 255) / max(w, 1)),
				G: uint8((y * 255) / max(h, 1)),
				B: uint8(((x + y) * 127) / max(w+h, 1)),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create(%q) error = %v", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatalf("png.Encode(%q) error = %v", path, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close(%q) error = %v", path, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", path, err)
	}
	return info.Size()
}

func writeNoisyPNG(t *testing.T, path string, w, h int) int64 {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) error = %v", path, err)
	}
	rng := rand.New(rand.NewSource(42))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rng.Intn(256)),
				G: uint8(rng.Intn(256)),
				B: uint8(rng.Intn(256)),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create(%q) error = %v", path, err)
	}
	enc := &png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatalf("png.Encode(%q) error = %v", path, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close(%q) error = %v", path, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", path, err)
	}
	return info.Size()
}

func TestCompressLosslessWebPAndReplacesReferences(t *testing.T) {
	uploadDir := t.TempDir()
	storedPath := "/2025/05/26/legacy-shot.png"
	diskPath := filepath.Join(uploadDir, filepath.FromSlash(strings.TrimPrefix(storedPath, "/")))
	origSize := writeGradientPNG(t, diskPath, 600, 400)

	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{
		ID:   10,
		Name: "legacy-shot.png",
		Path: storedPath,
		Type: "picture",
		Size: origSize,
		Hash: "orig-hash",
	})

	replacer := &stubRefReplacer{
		result: &domainmedia.ReferenceReplaceResult{
			Articles:     []domainmedia.AffectedEntity{{ID: 1, ShortURL: "hello"}},
			TotalUpdated: 1,
		},
	}
	hookCalled := false

	svc := NewService(repo, uploadDir, nil)
	svc.SetReferenceReplacer(replacer)
	svc.SetReferencesReplacedHook(func(_ context.Context, res *domainmedia.ReferenceReplaceResult) {
		if res != nil && res.TotalUpdated == 1 {
			hookCalled = true
		}
	})

	res, err := svc.Compress(context.Background(), 10, 512, true)
	if err != nil {
		t.Fatalf("Compress() error = %v", err)
	}
	if res.Skipped {
		t.Fatalf("Compress() unexpectedly skipped: %s", res.SkipReason)
	}
	if !res.Lossless {
		t.Fatalf("Compress() Lossless = false, want true for small gradient PNG")
	}
	if !res.PathChanged {
		t.Fatalf("Compress() PathChanged = false, want true")
	}
	if res.File.Path != "/2025/05/26/legacy-shot.webp" {
		t.Fatalf("File.Path = %q, want /2025/05/26/legacy-shot.webp", res.File.Path)
	}
	if res.File.Name != "legacy-shot.webp" {
		t.Fatalf("File.Name = %q, want legacy-shot.webp", res.File.Name)
	}
	if res.CompressedSize >= origSize {
		t.Fatalf("CompressedSize = %d, want < %d", res.CompressedSize, origSize)
	}
	if fileExists(diskPath) {
		t.Fatalf("old PNG %s should be removed after WebP conversion", diskPath)
	}
	newDiskPath := filepath.Join(uploadDir, "2025", "05", "26", "legacy-shot.webp")
	if !fileExists(newDiskPath) {
		t.Fatalf("new WebP %s should exist", newDiskPath)
	}
	if res.ThumbnailURL != "/uploads/thumbnails/2025/05/26/legacy-shot.webp" {
		t.Fatalf("ThumbnailURL = %q, want /uploads/thumbnails/2025/05/26/legacy-shot.webp", res.ThumbnailURL)
	}
	if len(replacer.calls) != 1 || replacer.calls[0].oldURL != "/uploads/2025/05/26/legacy-shot.png" || replacer.calls[0].newURL != "/uploads/2025/05/26/legacy-shot.webp" {
		t.Fatalf("unexpected ReplaceURLReferences calls: %+v", replacer.calls)
	}
	if !hookCalled {
		t.Fatalf("expected ISR references replaced hook to be invoked")
	}
}

func TestCompressLargeNoisyImageFitsTargetWithLossyFallback(t *testing.T) {
	uploadDir := t.TempDir()
	storedPath := "/2025/12/26/noisy.png"
	diskPath := filepath.Join(uploadDir, "2025", "12", "26", "noisy.png")
	origSize := writeNoisyPNG(t, diskPath, 800, 600)
	if origSize < 500*1024 {
		t.Fatalf("test fixture too small: %d bytes", origSize)
	}

	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{
		ID:   20,
		Name: "noisy.png",
		Path: storedPath,
		Type: "picture",
		Size: origSize,
		Hash: "noisy-hash",
	})

	svc := NewService(repo, uploadDir, nil)
	const targetKB = 100
	res, err := svc.Compress(context.Background(), 20, targetKB, true)
	if err != nil {
		t.Fatalf("Compress() error = %v", err)
	}
	if res.Skipped {
		t.Fatalf("Compress() unexpectedly skipped: %s", res.SkipReason)
	}
	if res.Lossless {
		t.Fatalf("expected lossy downgrade for high-entropy noisy image")
	}
	if !res.ReachedTarget {
		t.Fatalf("expected ReachedTarget = true, got CompressedSize = %d", res.CompressedSize)
	}
	if res.CompressedSize > targetKB*1024 {
		t.Fatalf("CompressedSize = %d, want <= %d", res.CompressedSize, targetKB*1024)
	}
}

func TestCompressValidationErrors(t *testing.T) {
	uploadDir := t.TempDir()
	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{ID: 1, Name: "doc.pdf", Path: "/files/doc.pdf", Type: "file", Size: 100, Hash: "h1"})
	repo.mustSeed(domainmedia.UploadFile{ID: 2, Name: "anim.gif", Path: "/pictures/anim.gif", Type: "picture", Size: 100, Hash: "h2"})
	repo.mustSeed(domainmedia.UploadFile{ID: 3, Name: "icon.svg", Path: "/pictures/icon.svg", Type: "picture", Size: 100, Hash: "h3"})

	svc := NewService(repo, uploadDir, nil)

	if _, err := svc.Compress(context.Background(), 1, 0, true); !errors.Is(err, domainmedia.ErrInvalidTargetSize) {
		t.Fatalf("expected ErrInvalidTargetSize, got %v", err)
	}
	if _, err := svc.Compress(context.Background(), 1, 500, true); !errors.Is(err, domainmedia.ErrNotImage) {
		t.Fatalf("expected ErrNotImage, got %v", err)
	}
	if _, err := svc.Compress(context.Background(), 2, 500, true); !errors.Is(err, domainmedia.ErrUnsupportedImageFormat) {
		t.Fatalf("expected ErrUnsupportedImageFormat for gif, got %v", err)
	}
	if _, err := svc.Compress(context.Background(), 3, 500, true); !errors.Is(err, domainmedia.ErrUnsupportedImageFormat) {
		t.Fatalf("expected ErrUnsupportedImageFormat for svg, got %v", err)
	}
}

func TestBackfillThumbnailsAndDeleteCleanup(t *testing.T) {
	uploadDir := t.TempDir()
	legacyPath := "/2025/01/13/old.png"
	legacyDisk := filepath.Join(uploadDir, "2025", "01", "13", "old.png")
	size := writeGradientPNG(t, legacyDisk, 200, 150)

	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{
		ID:   30,
		Name: "old.png",
		Path: legacyPath,
		Type: "picture",
		Size: size,
		Hash: "legacy-hash",
	})
	repo.mustSeed(domainmedia.UploadFile{
		ID:   31,
		Name: "vector.svg",
		Path: "/2025/01/13/vector.svg",
		Type: "picture",
		Size: 12,
		Hash: "svg-hash",
	})

	svc := NewService(repo, uploadDir, nil)
	if got := svc.ThumbnailURLFor("/uploads" + legacyPath); got != "" {
		t.Fatalf("expected empty thumbnail before backfill, got %q", got)
	}

	first, err := svc.BackfillThumbnails(context.Background())
	if err != nil {
		t.Fatalf("BackfillThumbnails() error = %v", err)
	}
	if first.Total != 2 || first.Generated != 1 || first.Skipped != 1 || first.Failed != 0 {
		t.Fatalf("unexpected first BackfillThumbnails result: %+v", first)
	}
	if got := svc.ThumbnailURLFor("/uploads" + legacyPath); got != "/uploads/thumbnails/2025/01/13/old.png" {
		t.Fatalf("ThumbnailURLFor after backfill = %q", got)
	}

	second, err := svc.BackfillThumbnails(context.Background())
	if err != nil {
		t.Fatalf("second BackfillThumbnails() error = %v", err)
	}
	if second.Generated != 0 || second.Skipped != 2 {
		t.Fatalf("unexpected second BackfillThumbnails result: %+v", second)
	}

	// Delete should also remove the thumbnail.
	if _, err := svc.Delete(context.Background(), 30); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if got := svc.ThumbnailURLFor("/uploads" + legacyPath); got != "" {
		t.Fatalf("thumbnail should be deleted with original, still got %q", got)
	}
}

func TestPreviewCompressAndReuseToken(t *testing.T) {
	uploadDir := t.TempDir()
	storedPath := "/2025/05/26/preview-sample.png"
	diskPath := filepath.Join(uploadDir, "2025", "05", "26", "preview-sample.png")
	origSize := writeNoisyPNG(t, diskPath, 600, 400)

	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{
		ID:   40,
		Name: "preview-sample.png",
		Path: storedPath,
		Type: "picture",
		Size: origSize,
		Hash: "preview-hash",
	})

	svc := NewService(repo, uploadDir, nil)
	preview, err := svc.PreviewCompress(context.Background(), 40, 120, true)
	if err != nil {
		t.Fatalf("PreviewCompress() error = %v", err)
	}
	if preview.Skipped || preview.PreviewToken == "" {
		t.Fatalf("expected non-skipped preview with token, got %+v", preview)
	}
	if preview.OriginalWidth != 600 || preview.OriginalHeight != 400 {
		t.Fatalf("unexpected original dimensions: %dx%d", preview.OriginalWidth, preview.OriginalHeight)
	}
	if preview.PSNR <= 0 || preview.SSIM <= 0 || preview.SSIM > 1 {
		t.Fatalf("expected valid PSNR/SSIM, got PSNR=%v SSIM=%v", preview.PSNR, preview.SSIM)
	}
	// Disk file must remain untouched during preview.
	if !fileExists(diskPath) {
		t.Fatalf("original file should still exist after preview")
	}

	previewBytes, ct, err := svc.GetCompressPreview(preview.PreviewToken)
	if err != nil {
		t.Fatalf("GetCompressPreview() error = %v", err)
	}
	if ct != "image/webp" || int64(len(previewBytes)) != preview.CompressedSize {
		t.Fatalf("unexpected preview payload: ct=%q len=%d want=%d", ct, len(previewBytes), preview.CompressedSize)
	}

	// Confirm via token should reuse bytes and consume token.
	applied, err := svc.CompressWithToken(context.Background(), 40, 120, true, preview.PreviewToken)
	if err != nil {
		t.Fatalf("CompressWithToken() error = %v", err)
	}
	if applied.CompressedSize != preview.CompressedSize || applied.SSIM != preview.SSIM {
		t.Fatalf("applied result mismatch: got size=%d ssim=%v, want size=%d ssim=%v", applied.CompressedSize, applied.SSIM, preview.CompressedSize, preview.SSIM)
	}
	if _, _, err := svc.GetCompressPreview(preview.PreviewToken); err == nil {
		t.Fatalf("expected preview token to be consumed after apply")
	}
}

func TestInspectFileStatusAndStatusFilterAndSyncStream(t *testing.T) {
	uploadDir := t.TempDir()
	legacyDisk := filepath.Join(uploadDir, "2025", "05", "26", "big.png")
	bigSize := writeGradientPNG(t, legacyDisk, 300, 200)

	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{
		ID:   50,
		Name: "missing.png",
		Path: "/2025/05/26/missing.png",
		Type: "picture",
		Size: 1024,
		Hash: "missing-hash",
	})

	svc := NewService(repo, uploadDir, nil)

	// Before sync: record 50 has missing disk file.
	missingRes, err := svc.ListWithFilter(context.Background(), domainmedia.ListFilter{Status: "missing_file"}, 1, 10)
	if err != nil {
		t.Fatalf("ListWithFilter(missing_file) error = %v", err)
	}
	if missingRes.Total != 1 || missingRes.Items[0].ID != 50 {
		t.Fatalf("expected missing_file to match ID 50, got %+v", missingRes)
	}

	// Unified stream sync should index big.png, remove missing.png, and generate thumbnail for big.png.
	var events []SyncStreamEvent
	if err := svc.SyncAndOptimizeStream(context.Background(), func(ev SyncStreamEvent) error {
		events = append(events, ev)
		return nil
	}); err != nil {
		t.Fatalf("SyncAndOptimizeStream() error = %v", err)
	}
	if len(events) == 0 || events[len(events)-1].Phase != "done" {
		t.Fatalf("expected stream to finish with done event, got %+v", events)
	}
	doneEv := events[len(events)-1]
	if doneEv.Index == nil || doneEv.Index.Created != 1 || doneEv.Index.Deleted != 1 {
		t.Fatalf("unexpected sync index summary: %+v", doneEv.Index)
	}
	if doneEv.Thumbnails == nil || doneEv.Thumbnails.Generated != 1 {
		t.Fatalf("unexpected thumbnail summary: %+v", doneEv.Thumbnails)
	}

	// Verify SSE done payload serializes with camelCase JSON keys expected by admin UI.
	rawDone, err := json.Marshal(doneEv)
	if err != nil {
		t.Fatalf("json.Marshal(doneEv) error = %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(rawDone, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(doneEv) error = %v", err)
	}
	idxMap, ok := decoded["index"].(map[string]any)
	if !ok || idxMap["scanned"] == nil || idxMap["created"] == nil || idxMap["deleted"] == nil {
		t.Fatalf("expected camelCase index fields in SSE JSON, got %s", string(rawDone))
	}
	thMap, ok := decoded["thumbnails"].(map[string]any)
	if !ok || thMap["total"] == nil || thMap["generated"] == nil || thMap["skipped"] == nil {
		t.Fatalf("expected camelCase thumbnails fields in SSE JSON, got %s", string(rawDone))
	}

	// After sync + thumbnail generation, big.png has disk file and thumbnail -> status is ready.
	readyRes, err := svc.ListWithFilter(context.Background(), domainmedia.ListFilter{Status: "ready"}, 1, 10)
	if err != nil {
		t.Fatalf("ListWithFilter(ready) error = %v", err)
	}
	if readyRes.Total != 1 || readyRes.Items[0].Size != bigSize {
		t.Fatalf("expected ready to contain big.png, got %+v", readyRes)
	}
}
