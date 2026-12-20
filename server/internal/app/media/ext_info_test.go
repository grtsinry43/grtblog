package media

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

type stubOrphanScanner struct {
	refs []string
	err  error
}

func (s *stubOrphanScanner) CollectReferencedUploadPaths(_ context.Context) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.refs, nil
}

type stubExtInfoStore struct {
	records []domainmedia.ContentExtInfoRecord
	updated map[string][]byte
}

func (s *stubExtInfoStore) ListContentExtInfoRecords(_ context.Context) ([]domainmedia.ContentExtInfoRecord, error) {
	return s.records, nil
}

func (s *stubExtInfoStore) UpdateContentExtInfo(_ context.Context, kind string, id int64, extInfo []byte) error {
	if s.updated == nil {
		s.updated = make(map[string][]byte)
	}
	s.updated[kind+":"+string(rune('0'+id))] = extInfo
	for i := range s.records {
		if s.records[i].Kind == kind && s.records[i].ID == id {
			s.records[i].ExtInfo = extInfo
		}
	}
	return nil
}

func TestScanOrphansNormalizesPathsAndSortsBySizeDesc(t *testing.T) {
	repo := newMemoryRepo()
	repo.mustSeed(domainmedia.UploadFile{ID: 1, Name: "used.png", Path: "/2025/05/26/used.png", Type: "picture", Size: 1000})
	repo.mustSeed(domainmedia.UploadFile{ID: 2, Name: "thumb-ref.webp", Path: "/2025/05/26/thumb-ref.webp", Type: "picture", Size: 2000})
	repo.mustSeed(domainmedia.UploadFile{ID: 3, Name: "中文 图.png", Path: "/2025/05/26/中文 图.png", Type: "picture", Size: 3000})
	repo.mustSeed(domainmedia.UploadFile{ID: 4, Name: "orphan-small.png", Path: "/2025/05/26/orphan-small.png", Type: "picture", Size: 500})
	repo.mustSeed(domainmedia.UploadFile{ID: 5, Name: "orphan-big.png", Path: "/2025/05/26/orphan-big.png", Type: "picture", Size: 9000})

	svc := NewService(repo, t.TempDir(), nil)
	svc.SetOrphanScanner(&stubOrphanScanner{
		refs: []string{
			"/uploads/2025/05/26/used.png?v=2",
			"/uploads/thumbnails/2025/05/26/thumb-ref.webp",
			"/uploads/2025/05/26/%E4%B8%AD%E6%96%87%20%E5%9B%BE.png",
		},
	})

	res, err := svc.ScanOrphans(context.Background())
	if err != nil {
		t.Fatalf("ScanOrphans() error = %v", err)
	}
	if res.TotalUploads != 5 || res.OrphanCount != 2 || res.TotalBytes != 9500 {
		t.Fatalf("unexpected orphan scan summary: %+v", res)
	}
	if res.Items[0].ID != 5 || res.Items[1].ID != 4 {
		t.Fatalf("expected orphans sorted by size desc [5, 4], got [%d, %d]", res.Items[0].ID, res.Items[1].ID)
	}
}

func TestEnrichContentExtInfoPreservesFieldsAndAddsThumbnail(t *testing.T) {
	uploadDir := t.TempDir()
	diskPath := filepath.Join(uploadDir, "2025", "05", "26", "hero.png")
	writeGradientPNG(t, diskPath, 640, 360)

	svc := NewService(newMemoryRepo(), uploadDir, nil)

	initialExtInfo := []byte(`{
		"moment": {"weather": "sunny", "mood": "calm"},
		"images": [
			{"id": "https://external.example/pic.jpg", "width": 800, "height": 600, "color": "#112233"}
		]
	}`)
	content := "![local](/uploads/2025/05/26/hero.png)\n<img src=\"https://external.example/pic.jpg\" />"

	nextBytes, changed, enriched := svc.EnrichContentExtInfo(content, "", initialExtInfo, false)
	if !changed || enriched != 1 {
		t.Fatalf("expected changed=true enriched=1, got changed=%v enriched=%d", changed, enriched)
	}

	var parsed map[string]any
	if err := json.Unmarshal(nextBytes, &parsed); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	momentObj, ok := parsed["moment"].(map[string]any)
	if !ok || momentObj["weather"] != "sunny" {
		t.Fatalf("expected moment metadata to be preserved, got %+v", parsed["moment"])
	}

	images, ok := parsed["images"].([]any)
	if !ok || len(images) != 2 {
		t.Fatalf("expected 2 images in ext_info, got %+v", parsed["images"])
	}
	localImg := images[0].(map[string]any)
	if localImg["id"] != "/uploads/2025/05/26/hero.png" ||
		int(localImg["width"].(float64)) != 640 ||
		int(localImg["height"].(float64)) != 360 ||
		localImg["color"] == "" ||
		localImg["thumbnail"] != "/uploads/thumbnails/2025/05/26/hero.png" {
		t.Fatalf("unexpected enriched local image entry: %+v", localImg)
	}
	extImg := images[1].(map[string]any)
	if extImg["id"] != "https://external.example/pic.jpg" || extImg["color"] != "#112233" {
		t.Fatalf("expected external image entry preserved, got %+v", extImg)
	}

	// Second call must be idempotent.
	_, changedAgain, _ := svc.EnrichContentExtInfo(content, "", nextBytes, false)
	if changedAgain {
		t.Fatalf("expected second EnrichContentExtInfo to be idempotent")
	}
}

func TestBackfillContentExtInfoStreamUpdatesAndInvalidatesISR(t *testing.T) {
	uploadDir := t.TempDir()
	writeGradientPNG(t, filepath.Join(uploadDir, "pictures", "post.png"), 400, 300)

	store := &stubExtInfoStore{
		records: []domainmedia.ContentExtInfoRecord{
			{
				Kind:     "article",
				ID:       1,
				Title:    "Legacy Post",
				ShortURL: "legacy-post",
				Content:  "![pic](/uploads/pictures/post.png)",
			},
			{
				Kind:     "page",
				ID:       2,
				Title:    "No Image Page",
				ShortURL: "about",
				Content:  "plain text",
			},
		},
	}

	var isrHookResult *domainmedia.ReferenceReplaceResult
	svc := NewService(newMemoryRepo(), uploadDir, nil)
	svc.SetContentExtInfoStore(store)
	svc.SetReferencesReplacedHook(func(_ context.Context, res *domainmedia.ReferenceReplaceResult) {
		isrHookResult = res
	})

	var events []ExtInfoBackfillEvent
	if err := svc.BackfillContentExtInfoStream(context.Background(), func(ev ExtInfoBackfillEvent) error {
		events = append(events, ev)
		return nil
	}); err != nil {
		t.Fatalf("BackfillContentExtInfoStream() error = %v", err)
	}

	last := events[len(events)-1]
	if last.Phase != "done" || last.Summary == nil {
		t.Fatalf("expected done event with summary, got %+v", last)
	}
	if last.Summary.TotalContents != 2 || last.Summary.UpdatedContents != 1 || last.Summary.SkippedContents != 1 || last.Summary.EnrichedImages != 1 {
		t.Fatalf("unexpected backfill summary: %+v", last.Summary)
	}
	if isrHookResult == nil || len(isrHookResult.Articles) != 1 || isrHookResult.Articles[0].ShortURL != "legacy-post" {
		t.Fatalf("expected ISR hook to include updated article, got %+v", isrHookResult)
	}
}
