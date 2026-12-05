package extension

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

const maxResolvedExtensionIDs = 50

var (
	resolverMarkdownParser = goldmark.New()
	containerOpenLineRe    = regexp.MustCompile(`(?m)^ {0,3}(?:>[ \t]*)*:::[ \t]*([^\r\n]*)`)
	containerNameRe        = regexp.MustCompile(`^(?:\[([^\]\s]+)\]|([^\s\[{]+))`)
	containerAttrRe        = regexp.MustCompile(`([A-Za-z][\w-]*)\s*=\s*(?:"((?:\\.|[^"\\])*)"|'((?:\\.|[^'\\])*)'|([^\s]+))`)
	containerEscapeRe      = regexp.MustCompile(`\\(.)`)
)

// ResolvedExtensionRef is the public immutable runtime descriptor returned to the frontend.
type ResolvedExtensionRef struct {
	ID            string `json:"id"`
	Version       string `json:"version"`
	Kind          string `json:"kind"`
	Isolation     string `json:"isolation"`
	Entry         string `json:"entry"`
	Style         string `json:"style,omitempty"`
	AssetBase     string `json:"assetBase"`
	Digest        string `json:"digest"`
	ReserveHeight string `json:"reserveHeight,omitempty"`
	FallbackText  string `json:"fallbackText,omitempty"`
}

func collectCodeIntervals(source string) [][2]int {
	raw := []byte(source)
	doc := resolverMarkdownParser.Parser().Parse(text.NewReader(raw))
	var intervals [][2]int
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindFencedCodeBlock, ast.KindCodeBlock:
			// Include the opening/closing fence lines around fenced code blocks too.
			lines := n.Lines()
			if lines.Len() > 0 {
				first := lines.At(0).Start
				last := lines.At(lines.Len() - 1).Stop
				// Expand backward to start of opening fence line and forward to end of closing fence line.
				lineStart := strings.LastIndexByte(source[:first], '\n')
				if lineStart < 0 {
					lineStart = 0
				} else {
					lineStart++
				}
				lineEnd := last
				if n.Kind() == ast.KindFencedCodeBlock && last < len(source) {
					if idx := strings.IndexByte(source[last:], '\n'); idx >= 0 {
						after := last + idx + 1
						if nextNl := strings.IndexByte(source[after:], '\n'); nextNl >= 0 {
							lineEnd = after + nextNl
						} else {
							lineEnd = len(source)
						}
					}
				}
				intervals = append(intervals, [2]int{lineStart, lineEnd})
			}
			return ast.WalkSkipChildren, nil
		case ast.KindCodeSpan:
			for child := n.FirstChild(); child != nil; child = child.NextSibling() {
				if t, ok := child.(*ast.Text); ok {
					intervals = append(intervals, [2]int{t.Segment.Start, t.Segment.Stop})
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return intervals
}

func isProtectedRange(intervals [][2]int, start, end int) bool {
	for _, iv := range intervals {
		if start < iv[1] && end > iv[0] {
			return true
		}
	}
	return false
}

func parseContainerHeader(info string) (string, map[string]string) {
	info = strings.TrimSpace(info)
	if strings.HasPrefix(info, "component ") {
		info = strings.TrimSpace(strings.TrimPrefix(info, "component "))
	}
	nameMatch := containerNameRe.FindStringSubmatch(info)
	attrs := make(map[string]string)
	if nameMatch == nil {
		return "", attrs
	}
	name := nameMatch[1] + nameMatch[2]
	raw := strings.TrimSpace(info[len(nameMatch[0]):])
	if strings.HasPrefix(raw, "{") && strings.HasSuffix(raw, "}") {
		raw = strings.TrimSpace(raw[1 : len(raw)-1])
	}
	for _, match := range containerAttrRe.FindAllStringSubmatchIndex(raw, -1) {
		value := ""
		for group := 2; group <= 4; group++ {
			start, end := match[group*2], match[group*2+1]
			if start < 0 {
				continue
			}
			value = raw[start:end]
			if group != 4 {
				value = containerEscapeRe.ReplaceAllStringFunc(value, func(escaped string) string {
					if escaped == `\n` {
						return "\n"
					}
					return escaped[1:]
				})
			}
			break
		}
		attrs[raw[match[2]:match[3]]] = html.UnescapeString(value)
	}
	return name, attrs
}

// ExtractReferencedExtIDs scans markdown outside code blocks/spans and returns unique valid ext IDs.
func ExtractReferencedExtIDs(markdown string) []string {
	if !strings.Contains(markdown, ":::") {
		return nil
	}
	protected := collectCodeIntervals(markdown)
	seen := make(map[string]struct{})
	var ids []string

	for _, m := range containerOpenLineRe.FindAllStringSubmatchIndex(markdown, -1) {
		if isProtectedRange(protected, m[0], m[1]) {
			continue
		}
		name, attrs := parseContainerHeader(markdown[m[2]:m[3]])
		if name != "ext" {
			continue
		}
		use := strings.TrimSpace(attrs["use"])
		if !ExtensionIDRegex.MatchString(use) {
			continue
		}
		if _, exists := seen[use]; exists {
			continue
		}
		seen[use] = struct{}{}
		ids = append(ids, use)
	}
	return ids
}

// ResolveEnabledByIDs resolves public immutable metadata for enabled installed extensions matching ids.
func (s *Service) ResolveEnabledByIDs(ctx context.Context, ids []string) ([]ResolvedExtensionRef, error) {
	if s == nil || s.repo == nil || len(ids) == 0 {
		return nil, nil
	}

	seen := make(map[string]struct{}, len(ids))
	refs := make([]ResolvedExtensionRef, 0, len(ids))

	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		if !ExtensionIDRegex.MatchString(id) {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if len(seen) > maxResolvedExtensionIDs {
			break
		}

		ext, err := s.repo.GetExtensionByExtID(ctx, id)
		if err != nil {
			if errors.Is(err, domainext.ErrExtensionNotFound) {
				continue
			}
			return nil, err
		}
		if !ext.Enabled {
			continue
		}

		ref, ok := buildResolvedRef(ext)
		if ok {
			refs = append(refs, ref)
		}
	}
	return refs, nil
}

// ResolveForMarkdown extracts ::: ext references from markdown and resolves enabled extensions.
func (s *Service) ResolveForMarkdown(ctx context.Context, markdown string) ([]ResolvedExtensionRef, error) {
	ids := ExtractReferencedExtIDs(markdown)
	if len(ids) == 0 {
		return nil, nil
	}
	return s.ResolveEnabledByIDs(ctx, ids)
}

func buildResolvedRef(ext *domainext.Extension) (ResolvedExtensionRef, bool) {
	if ext == nil || !ext.Enabled || ext.FilesDigest == "" {
		return ResolvedExtensionRef{}, false
	}
	var manifest ExtensionManifest
	if err := json.Unmarshal(ext.Manifest, &manifest); err != nil {
		return ResolvedExtensionRef{}, false
	}

	entryRel := strings.TrimPrefix(manifest.Entry, "dist/")
	if !IsSafeRelativePosixPath(entryRel, "") {
		return ResolvedExtensionRef{}, false
	}
	assetBase := "/ext/" + ext.Namespace + "/" + ext.Name + "@" + ext.FilesDigest
	ref := ResolvedExtensionRef{
		ID:        ext.ExtID,
		Version:   ext.Version,
		Kind:      ext.Kind,
		Isolation: ext.Isolation,
		Entry:     assetBase + "/" + entryRel,
		AssetBase: assetBase,
		Digest:    ext.FilesDigest,
	}
	if manifest.Style != "" {
		styleRel := strings.TrimPrefix(manifest.Style, "dist/")
		if IsSafeRelativePosixPath(styleRel, "") {
			ref.Style = assetBase + "/" + styleRel
		}
	}
	if manifest.Block != nil {
		ref.ReserveHeight = manifest.Block.ReserveHeight
		ref.FallbackText = manifest.Block.FallbackText
	}
	return ref, true
}

// DegradeExtBlocks replaces entire `::: ext ... :::` blocks outside code blocks/spans
// with clean quote fallbacks so non-interactive exports never leak container syntax or raw JSON.
func DegradeExtBlocks(markdown, canonicalURL string, fallbackLookup func(extID string) string) string {
	if !strings.Contains(markdown, ":::") {
		return markdown
	}
	protected := collectCodeIntervals(markdown)
	matches := containerOpenLineRe.FindAllStringSubmatchIndex(markdown, -1)
	if len(matches) == 0 {
		return markdown
	}

	var b strings.Builder
	pos := 0
	for i := 0; i < len(matches); i++ {
		m := matches[i]
		if m[0] < pos || isProtectedRange(protected, m[0], m[1]) {
			continue
		}
		name, attrs := parseContainerHeader(markdown[m[2]:m[3]])
		if name != "ext" {
			continue
		}

		// Find matching closing `:::` line for this `ext` block, respecting nested container lines.
		endIdx := m[1]
		depth := 1
		foundClose := false
		for j := i + 1; j < len(matches); j++ {
			nextM := matches[j]
			if isProtectedRange(protected, nextM[0], nextM[1]) {
				continue
			}
			innerInfo := strings.TrimSpace(markdown[nextM[2]:nextM[3]])
			if innerInfo == "" {
				depth--
				if depth == 0 {
					endIdx = nextM[1]
					foundClose = true
					i = j
					break
				}
			} else {
				depth++
			}
		}
		if !foundClose {
			// Unclosed block: only rewrite the opening line rather than swallowing the rest of the document.
			endIdx = m[1]
		}

		prefix := markdown[m[0] : m[0]+strings.Index(markdown[m[0]:m[1]], ":::")]
		label := resolveDegradeLabel(attrs, fallbackLookup)
		replacement := "> [交互组件：" + label + "]"
		if strings.TrimSpace(canonicalURL) != "" {
			replacement += "（[前往原文查看](<" + strings.TrimSpace(canonicalURL) + ">)）"
		}
		if strings.Contains(prefix, ">") {
			replacement = prefix + strings.ReplaceAll(replacement, "\n", "\n"+prefix)
		}

		b.WriteString(markdown[pos:m[0]])
		b.WriteString(replacement)
		pos = endIdx
	}
	b.WriteString(markdown[pos:])
	return b.String()
}

func resolveDegradeLabel(attrs map[string]string, fallbackLookup func(extID string) string) string {
	use := strings.TrimSpace(attrs["use"])
	if fallbackLookup != nil && use != "" {
		if looked := strings.TrimSpace(fallbackLookup(use)); looked != "" {
			return sanitizeInlineLabel(looked)
		}
	}
	for _, key := range []string{"fallback", "label", "title"} {
		if val := strings.TrimSpace(attrs[key]); val != "" {
			return sanitizeInlineLabel(val)
		}
	}
	if use != "" {
		return sanitizeInlineLabel(use)
	}
	return "交互组件"
}

func sanitizeInlineLabel(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "[", "(")
	s = strings.ReplaceAll(s, "]", ")")
	return strings.TrimSpace(s)
}
