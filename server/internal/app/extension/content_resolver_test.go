package extension

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

func TestExtractReferencedExtIDs(t *testing.T) {
	md := strings.Join([]string{
		"# Title",
		`::: ext use="grtblog-demo/svelte-counter" initial="1"`,
		"hello",
		":::",
		"",
		"Inline ``::: ext use=\"ignored/inline\"`` should be skipped.",
		"",
		"```markdown",
		`::: ext use="ignored/fence"`,
		":::",
		"```",
		"",
		`::: ext use="bad-id"`,
		":::",
		"",
		`::: ext use="grtblog-demo/svelte-counter"`,
		":::",
		`::: ext use="grtblog-demo/vanilla-note" title="Note"`,
		":::",
	}, "\n")

	ids := ExtractReferencedExtIDs(md)
	if len(ids) != 2 || ids[0] != "grtblog-demo/svelte-counter" || ids[1] != "grtblog-demo/vanilla-note" {
		t.Fatalf("unexpected extracted IDs: %#v", ids)
	}
}

func TestResolveForMarkdownFiltersDisabledAndMissing(t *testing.T) {
	repo := newMemRepo()
	enabledManifest, _ := json.Marshal(ExtensionManifest{
		SchemaVersion: 1,
		Name:          "svelte-counter",
		Version:       "0.1.0",
		Kind:          "block",
		DisplayName:   "Counter",
		Engine:        &EngineSpec{SDK: 1},
		Entry:         "dist/entry.js",
		Style:         "dist/style.css",
		Isolation:     "shadow",
		Block: &BlockMeta{
			Label:          "Counter",
			ReserveHeight:  "120px",
			FallbackText:   "[Counter fallback]",
			InsertTemplate: "::: ext use=\"grtblog-demo/svelte-counter\"\n:::",
		},
	})
	_ = repo.CreateExtension(context.Background(), &domainext.Extension{
		SourceID:    1,
		ExtID:       "grtblog-demo/svelte-counter",
		Namespace:   "grtblog-demo",
		Name:        "svelte-counter",
		Kind:        "block",
		Version:     "0.1.0",
		Isolation:   "shadow",
		FilesDigest: strings.Repeat("a", 64),
		Manifest:    enabledManifest,
		Lockfile:    json.RawMessage(`{}`),
		Enabled:     true,
	})
	_ = repo.CreateExtension(context.Background(), &domainext.Extension{
		SourceID:    1,
		ExtID:       "grtblog-demo/disabled-ext",
		Namespace:   "grtblog-demo",
		Name:        "disabled-ext",
		Kind:        "block",
		Version:     "0.1.0",
		Isolation:   "shadow",
		FilesDigest: strings.Repeat("b", 64),
		Manifest:    enabledManifest,
		Lockfile:    json.RawMessage(`{}`),
		Enabled:     false,
	})

	svc := NewService(repo, nil, nil, nil, nil)
	md := `::: ext use="grtblog-demo/svelte-counter"
:::
::: ext use="grtblog-demo/disabled-ext"
:::
::: ext use="grtblog-demo/missing-ext"
:::`

	refs, err := svc.ResolveForMarkdown(context.Background(), md)
	if err != nil {
		t.Fatalf("ResolveForMarkdown failed: %v", err)
	}
	if len(refs) != 1 {
		t.Fatalf("expected 1 enabled ref, got %+v", refs)
	}
	ref := refs[0]
	wantBase := "/ext/grtblog-demo/svelte-counter@" + strings.Repeat("a", 64)
	if ref.ID != "grtblog-demo/svelte-counter" || ref.AssetBase != wantBase || ref.Entry != wantBase+"/entry.js" || ref.Style != wantBase+"/style.css" {
		t.Fatalf("unexpected resolved ref: %+v", ref)
	}
	if ref.ReserveHeight != "120px" || ref.FallbackText != "[Counter fallback]" {
		t.Fatalf("expected reserveHeight and fallbackText propagated, got %+v", ref)
	}
}

func TestDegradeExtBlocks(t *testing.T) {
	src := strings.Join([]string{
		"Intro paragraph.",
		"",
		`::: ext use="grtblog-demo/svelte-counter" label="互动计数器"`,
		`{"series":[1,2,3]}`,
		":::",
		"",
		"```md",
		`::: ext use="grtblog-demo/example"`,
		`{"raw":true}`,
		":::",
		"```",
		"",
		`> ::: ext use="grtblog-demo/vanilla-note"`,
		`> inside quote`,
		`> :::`,
	}, "\n")

	got := DegradeExtBlocks(src, "https://blog.example/posts/demo/", nil)
	if strings.Contains(got, `{"series":[1,2,3]}`) {
		t.Fatalf("expected raw JSON body inside ext block to be removed, got:\n%s", got)
	}
	if !strings.Contains(got, `> [交互组件：互动计数器]（[前往原文查看](<https://blog.example/posts/demo/>)）`) {
		t.Fatalf("expected degraded quote with link, got:\n%s", got)
	}
	if !strings.Contains(got, "```md\n::: ext use=\"grtblog-demo/example\"\n{\"raw\":true}\n:::\n```") {
		t.Fatalf("expected fenced code example to remain untouched, got:\n%s", got)
	}
	if !strings.Contains(got, `> > [交互组件：grtblog-demo/vanilla-note]（[前往原文查看](<https://blog.example/posts/demo/>)）`) {
		t.Fatalf("expected blockquote prefix preserved, got:\n%s", got)
	}
}
