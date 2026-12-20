package media

import (
	"context"
	"image"
	"path/filepath"
	"testing"
	"time"

	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

func waitForJobTerminal(t *testing.T, svc *Service, id string, timeout time.Duration) *MediaJobSnapshot {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		snap, ok := svc.GetJob(id)
		if !ok {
			t.Fatalf("job %s disappeared", id)
		}
		if !isActiveJobStatus(snap.Status) {
			return snap
		}
		time.Sleep(15 * time.Millisecond)
	}
	snap, _ := svc.GetJob(id)
	t.Fatalf("timed out waiting for job %s, last status=%s", id, snap.Status)
	return nil
}

func TestComputeItemCooldownAndLosslessHeuristic(t *testing.T) {
	if got := computeItemCooldown(100 * time.Millisecond); got != mediaMinItemCooldown {
		t.Fatalf("expected floor %v, got %v", mediaMinItemCooldown, got)
	}
	if got := computeItemCooldown(2 * time.Second); got != 1200*time.Millisecond {
		t.Fatalf("expected 1200ms, got %v", got)
	}
	if got := computeItemCooldown(10 * time.Second); got != mediaMaxItemCooldown {
		t.Fatalf("expected cap %v, got %v", mediaMaxItemCooldown, got)
	}

	// 4000x3000 (12MP) with 5MB file and 500KB target skips lossless trial
	if shouldTryLosslessWebP(image.Rect(0, 0, 4000, 3000), 5*1024*1024, 500*1024) {
		t.Fatalf("expected giant photo far above target to skip lossless trial")
	}
	// Small 800x600 image always tries lossless first
	if !shouldTryLosslessWebP(image.Rect(0, 0, 800, 600), 2*1024*1024, 500*1024) {
		t.Fatalf("expected modest-resolution image to try lossless first")
	}
}

func TestMediaJobManager_CompressBatchAndQualitySplit(t *testing.T) {
	uploadDir := t.TempDir()
	p1 := filepath.Join(uploadDir, "2025", "05", "a.png")
	p2 := filepath.Join(uploadDir, "2025", "05", "b.png")
	s1 := writeNoisyPNG(t, p1, 400, 300)
	s2 := writeGradientPNG(t, p2, 320, 240)

	repo := newMemoryRepo()
	f1 := &domainmedia.UploadFile{Name: "a.png", Path: "/2025/05/a.png", Type: "picture", Size: s1, Hash: "h1"}
	f2 := &domainmedia.UploadFile{Name: "b.png", Path: "/2025/05/b.png", Type: "picture", Size: s2, Hash: "h2"}
	_ = repo.Create(context.Background(), f1)
	_ = repo.Create(context.Background(), f2)

	svc := NewService(repo, uploadDir, nil)
	svc.disablePacing = true

	// Single preview keeps PSNR/SSIM metrics enabled
	preview, err := svc.PreviewCompress(context.Background(), f1.ID, 200, true)
	if err != nil {
		t.Fatalf("PreviewCompress failed: %v", err)
	}
	if preview.Skipped {
		t.Fatalf("expected noisy PNG preview not to be skipped")
	}
	if preview.PSNR <= 0 || preview.SSIM <= 0 {
		t.Fatalf("expected preview to compute PSNR/SSIM, got psnr=%v ssim=%v", preview.PSNR, preview.SSIM)
	}

	// Batch job runs serially in background and skips PSNR/SSIM
	job, err := svc.StartCompressBatchJob(context.Background(), []int64{f1.ID, f2.ID}, 200, true)
	if err != nil {
		t.Fatalf("StartCompressBatchJob failed: %v", err)
	}
	if job.Total != 2 {
		t.Fatalf("expected 2 items, got %d", job.Total)
	}

	done := waitForJobTerminal(t, svc, job.ID, 15*time.Second)
	if done.Status != MediaJobStatusCompleted {
		t.Fatalf("expected completed, got %s (%s)", done.Status, done.Error)
	}
	if done.CompressSummary == nil || done.CompressSummary.Total != 2 || done.CompressSummary.Done+done.CompressSummary.Skipped != 2 {
		t.Fatalf("unexpected summary: %+v", done.CompressSummary)
	}
	if done.CompressSummary.Done < 1 {
		t.Fatalf("expected at least 1 compressed item, got %+v", done.CompressSummary)
	}

	// Batch helper skips PSNR/SSIM explicitly
	p3 := filepath.Join(uploadDir, "2025", "05", "c.png")
	s3 := writeNoisyPNG(t, p3, 300, 200)
	f3 := &domainmedia.UploadFile{Name: "c.png", Path: "/2025/05/c.png", Type: "picture", Size: s3, Hash: "h3"}
	_ = repo.Create(context.Background(), f3)
	batchRes, err := svc.compressForBatch(context.Background(), f3.ID, 120, true)
	if err != nil {
		t.Fatalf("compressForBatch failed: %v", err)
	}
	if batchRes.PSNR != 0 || batchRes.SSIM != 0 {
		t.Fatalf("expected batch compress to skip PSNR/SSIM, got psnr=%v ssim=%v", batchRes.PSNR, batchRes.SSIM)
	}
}

func TestMediaJobManager_SyncDedupeAndCancel(t *testing.T) {
	uploadDir := t.TempDir()
	_ = writeGradientPNG(t, filepath.Join(uploadDir, "2025", "05", "img1.png"), 200, 150)
	_ = writeGradientPNG(t, filepath.Join(uploadDir, "2025", "05", "img2.png"), 220, 160)

	repo := newMemoryRepo()
	svc := NewService(repo, uploadDir, nil)
	svc.disablePacing = true

	j1 := svc.StartSyncJob()
	done := waitForJobTerminal(t, svc, j1.ID, 10*time.Second)
	if done.Status != MediaJobStatusCompleted {
		t.Fatalf("expected sync completed, got %s (%s)", done.Status, done.Error)
	}
	if done.IndexSummary == nil || done.IndexSummary.Created != 2 {
		t.Fatalf("expected 2 created records, got %+v", done.IndexSummary)
	}
	if done.ThumbnailSummary == nil || done.ThumbnailSummary.Generated != 2 {
		t.Fatalf("expected 2 generated thumbnails, got %+v", done.ThumbnailSummary)
	}

	// Verify cancelling during real cooldown sleep aborts promptly
	svcSlow := NewService(repo, uploadDir, nil)
	f1 := &domainmedia.UploadFile{Name: "s1.png", Path: "/2025/05/s1.png", Type: "picture", Size: 1000, Hash: "hs1"}
	f2 := &domainmedia.UploadFile{Name: "s2.png", Path: "/2025/05/s2.png", Type: "picture", Size: 1000, Hash: "hs2"}
	f1.Size = writeNoisyPNG(t, filepath.Join(uploadDir, "2025", "05", "s1.png"), 300, 200)
	f2.Size = writeNoisyPNG(t, filepath.Join(uploadDir, "2025", "05", "s2.png"), 300, 200)
	_ = repo.Create(context.Background(), f1)
	_ = repo.Create(context.Background(), f2)

	slowJob, err := svcSlow.StartCompressBatchJob(context.Background(), []int64{f1.ID, f2.ID}, 120, true)
	if err != nil {
		t.Fatalf("start slow job: %v", err)
	}
	time.Sleep(30 * time.Millisecond)
	if _, ok := svcSlow.CancelJob(slowJob.ID); !ok {
		t.Fatalf("expected CancelJob to find %s", slowJob.ID)
	}
	cancelled := waitForJobTerminal(t, svcSlow, slowJob.ID, 5*time.Second)
	if cancelled.Status != MediaJobStatusCancelled {
		t.Fatalf("expected cancelled status, got %s", cancelled.Status)
	}
}

func TestMediaJobManager_PrunesExpiredFinishedJobsAndReconcilesOrphaned(t *testing.T) {
	svc := NewService(newMemoryRepo(), t.TempDir(), nil)
	mgr := svc.jobManager()

	// Expired finished job is pruned automatically on List
	_ = mgr.store.Save(context.Background(), MediaJobSnapshot{
		ID:        "expired",
		Type:      MediaJobTypeSync,
		Status:    MediaJobStatusCompleted,
		CreatedAt: time.Now().Add(-35 * time.Minute),
	}, 2*time.Millisecond)
	time.Sleep(10 * time.Millisecond)

	// Recent finished job remains visible
	_ = mgr.store.Save(context.Background(), MediaJobSnapshot{
		ID:        "recent",
		Type:      MediaJobTypeSync,
		Status:    MediaJobStatusCompleted,
		CreatedAt: time.Now().Add(-5 * time.Minute),
	}, mediaJobRetention)

	// Orphaned running job (e.g. persisted in Redis before a restart) reconciles cleanly to failed
	_ = mgr.store.Save(context.Background(), MediaJobSnapshot{
		ID:        "orphaned",
		Type:      MediaJobTypeCompressBatch,
		Status:    MediaJobStatusRunning,
		CreatedAt: time.Now().Add(-2 * time.Minute),
	}, mediaJobActiveTTL)

	list := svc.ListJobs()
	if len(list) != 2 {
		t.Fatalf("expected 2 non-expired jobs, got %d (%+v)", len(list), list)
	}
	var orphanedStatus MediaJobStatus
	for _, j := range list {
		if j.ID == "orphaned" {
			orphanedStatus = j.Status
		}
	}
	if orphanedStatus != MediaJobStatusFailed {
		t.Fatalf("expected orphaned running job to reconcile to failed, got %s", orphanedStatus)
	}
}
