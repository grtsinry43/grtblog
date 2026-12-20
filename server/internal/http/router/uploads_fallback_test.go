package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestUploadsWebPFallbackMiddleware(t *testing.T) {
	t.Parallel()

	uploadDir := t.TempDir()
	webpPath := filepath.Join(uploadDir, "2025", "05", "26", "shot.webp")
	if err := os.MkdirAll(filepath.Dir(webpPath), 0o755); err != nil {
		t.Fatalf("MkdirAll error = %v", err)
	}
	if err := os.WriteFile(webpPath, []byte("RIFFxxxxWEBP"), 0o644); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	existingPNG := filepath.Join(uploadDir, "2025", "05", "26", "still.png")
	if err := os.WriteFile(existingPNG, []byte("png-bytes"), 0o644); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	app := fiber.New()
	app.Use("/uploads", uploadsWebPFallbackMiddleware(uploadDir))
	app.Static("/uploads", uploadDir)

	// 1. Missing .png with sibling .webp -> 301 redirect
	req := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/26/shot.png?v=1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test error = %v", err)
	}
	if resp.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want 301", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/uploads/2025/05/26/shot.webp?v=1" {
		t.Fatalf("Location = %q, want /uploads/2025/05/26/shot.webp?v=1", loc)
	}

	// 2. Existing .png -> served directly (200)
	req2 := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/26/still.png", nil)
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("app.Test error = %v", err)
	}
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp2.StatusCode)
	}

	// 3. Missing .png with no sibling .webp -> 404
	req3 := httptest.NewRequest(http.MethodGet, "/uploads/2025/05/26/missing.png", nil)
	resp3, err := app.Test(req3)
	if err != nil {
		t.Fatalf("app.Test error = %v", err)
	}
	if resp3.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp3.StatusCode)
	}
}
