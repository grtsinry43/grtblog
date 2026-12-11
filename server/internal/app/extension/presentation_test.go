package extension

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

func TestParseAndValidatePresentation(t *testing.T) {
	// Empty / null / empty object normalize to nil
	for _, raw := range []string{"", "   ", "null", "{}", `{"effects":[],"inline":{"css":"  ","js":""}}`} {
		p, norm, err := ParseAndValidatePresentation([]byte(raw))
		if err != nil {
			t.Fatalf("expected nil error for %q, got %v", raw, err)
		}
		if p != nil || norm != nil {
			t.Fatalf("expected nil normalization for %q, got p=%+v norm=%s", raw, p, string(norm))
		}
	}

	// Valid effects + inline CSS
	validJSON := `{"effects":[{"use":"grtblog/drop-cap","params":{"variant":"jade"}}],"inline":{"css":"p { color: red; }"}}`
	p, norm, err := ParseAndValidatePresentation([]byte(validJSON))
	if err != nil {
		t.Fatalf("expected valid presentation, got %v", err)
	}
	if p == nil || len(p.Effects) != 1 || p.Effects[0].Use != "grtblog/drop-cap" || p.Inline == nil || p.Inline.CSS != "p { color: red; }" {
		t.Fatalf("unexpected parsed presentation: %+v", p)
	}
	if len(norm) == 0 {
		t.Fatalf("expected non-empty normalized bytes")
	}

	// Exceeding max 3 effects fails
	tooMany := `{"effects":[{"use":"grtblog/a1"},{"use":"grtblog/a2"},{"use":"grtblog/a3"},{"use":"grtblog/a4"}]}`
	if _, _, err := ParseAndValidatePresentation([]byte(tooMany)); !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for >3 effects, got %v", err)
	}

	// Duplicate effect fails
	dup := `{"effects":[{"use":"grtblog/letter"},{"use":"grtblog/letter"}]}`
	if _, _, err := ParseAndValidatePresentation([]byte(dup)); !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for duplicate effect, got %v", err)
	}

	// Invalid extension ID fails
	badID := `{"effects":[{"use":"not-valid"}]}`
	if _, _, err := ParseAndValidatePresentation([]byte(badID)); !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for invalid id, got %v", err)
	}

	// Unknown JSON field fails
	unknownField := `{"unknown":123}`
	if _, _, err := ParseAndValidatePresentation([]byte(unknownField)); !errors.Is(err, domainext.ErrInvalidManifest) {
		t.Fatalf("expected ErrInvalidManifest for unknown field, got %v", err)
	}

	// Oversized CSS fails
	bigCSS, _ := json.Marshal(ContentPresentation{Inline: &PresentationInline{CSS: strings.Repeat("a", MaxInlineCodeBytes+1)}})
	if _, _, err := ParseAndValidatePresentation(bigCSS); !errors.Is(err, domainext.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for oversized css, got %v", err)
	}
}

func TestValidatePresentationForSaveDeveloperGate(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	cfgRepo := newMemSysConfigRepo()
	svc := NewService(repo, nil, nil, nil, nil)
	svc.SetConfigRepository(cfgRepo)

	cssOnly := []byte(`{"inline":{"css":"h1 { letter-spacing: 0.05em; }"}}`)
	withJS := []byte(`{"inline":{"css":"h1{}","js":"export default { mount() {} }"}}`)
	withModifiedJS := []byte(`{"inline":{"css":"h1{}","js":"export default { mount() { console.log(1) } }"}}`)

	// Official mode: CSS is allowed
	if _, err := svc.ValidatePresentationForSave(ctx, cssOnly, nil); err != nil {
		t.Fatalf("expected CSS-only allowed in official mode, got %v", err)
	}

	// Official mode: adding inline JS is blocked
	if _, err := svc.ValidatePresentationForSave(ctx, withJS, nil); !errors.Is(err, domainext.ErrModeRestricted) {
		t.Fatalf("expected ErrModeRestricted adding inline JS in official mode, got %v", err)
	}

	// Official mode: keeping existing inline JS unchanged is allowed
	if _, err := svc.ValidatePresentationForSave(ctx, withJS, withJS); err != nil {
		t.Fatalf("expected unchanged existing inline JS allowed in official mode, got %v", err)
	}

	// Official mode: modifying existing inline JS is blocked
	if _, err := svc.ValidatePresentationForSave(ctx, withModifiedJS, withJS); !errors.Is(err, domainext.ErrModeRestricted) {
		t.Fatalf("expected ErrModeRestricted modifying existing inline JS in official mode, got %v", err)
	}

	// Official mode: clearing existing inline JS is allowed
	if _, err := svc.ValidatePresentationForSave(ctx, cssOnly, withJS); err != nil {
		t.Fatalf("expected clearing inline JS allowed in official mode, got %v", err)
	}

	// Developer mode: adding and modifying inline JS is allowed
	if _, err := svc.UpdateMode(ctx, domainext.ModeDeveloper, true); err != nil {
		t.Fatalf("UpdateMode(developer): %v", err)
	}
	if _, err := svc.ValidatePresentationForSave(ctx, withModifiedJS, withJS); err != nil {
		t.Fatalf("expected inline JS allowed in developer mode, got %v", err)
	}
}

func TestResolveForContentMergesAndFiltersKinds(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	svc := NewService(repo, nil, nil, nil, nil)

	_ = repo.CreateExtension(ctx, &domainext.Extension{
		SourceID: 1, ExtID: "grtblog/video", Namespace: "grtblog", Name: "video",
		Kind: "block", Version: "0.1.0", Isolation: "shadow", CommitSHA: "aaa", FilesDigest: "d1", Enabled: true,
		Manifest: json.RawMessage(`{"schemaVersion":1,"name":"video","version":"0.1.0","kind":"block","displayName":"Video","engine":{"sdk":1},"entry":"dist/entry.js","style":"dist/style.css"}`),
	})
	_ = repo.CreateExtension(ctx, &domainext.Extension{
		SourceID: 1, ExtID: "grtblog/drop-cap", Namespace: "grtblog", Name: "drop-cap",
		Kind: "page-effect", Version: "0.1.0", Isolation: "light", CommitSHA: "aaa", FilesDigest: "d2", Enabled: true,
		Manifest: json.RawMessage(`{"schemaVersion":1,"name":"drop-cap","version":"0.1.0","kind":"page-effect","displayName":"Drop Cap","engine":{"sdk":1},"entry":"dist/entry.js","style":"dist/style.css"}`),
	})
	_ = repo.CreateExtension(ctx, &domainext.Extension{
		SourceID: 1, ExtID: "grtblog/festive", Namespace: "grtblog", Name: "festive",
		Kind: "site-effect", Version: "0.1.0", Isolation: "light", CommitSHA: "aaa", FilesDigest: "d3", Enabled: true,
		Manifest: json.RawMessage(`{"schemaVersion":1,"name":"festive","version":"0.1.0","kind":"site-effect","displayName":"Festive","engine":{"sdk":1},"entry":"dist/entry.js"}`),
	})

	md := "Hello\n\n::: ext use=\"grtblog/video\"\n:::\n"
	// Deliberately include a site-effect and block inside presentation.effects to verify kind filtering
	pres := []byte(`{"effects":[{"use":"grtblog/drop-cap"},{"use":"grtblog/festive"},{"use":"grtblog/video"}]}`)

	refs, err := svc.ResolveForContent(ctx, md, pres)
	if err != nil {
		t.Fatalf("ResolveForContent: %v", err)
	}
	if len(refs) != 2 {
		t.Fatalf("expected 2 resolved refs (video block + drop-cap page-effect), got %d: %+v", len(refs), refs)
	}
	if refs[0].ID != "grtblog/video" || refs[0].Kind != "block" {
		t.Fatalf("unexpected first ref: %+v", refs[0])
	}
	if refs[1].ID != "grtblog/drop-cap" || refs[1].Kind != "page-effect" {
		t.Fatalf("unexpected second ref: %+v", refs[1])
	}
}
