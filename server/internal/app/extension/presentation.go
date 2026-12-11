package extension

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	domainext "github.com/grtsinry43/grtblog-v2/server/internal/domain/extension"
)

const (
	MaxContentPageEffects = 3
	MaxInlineCodeBytes    = 32 * 1024
	MaxEffectParamCount   = 32
	MaxEffectParamKeyLen  = 64
	MaxEffectParamValLen  = 1024
)

type PresentationEffect struct {
	Use    string            `json:"use"`
	Params map[string]string `json:"params,omitempty"`
}

type PresentationInline struct {
	CSS string `json:"css,omitempty"`
	JS  string `json:"js,omitempty"`
}

type ContentPresentation struct {
	Effects []PresentationEffect `json:"effects,omitempty"`
	Inline  *PresentationInline  `json:"inline,omitempty"`
}

// ParseAndValidatePresentation validates and normalizes raw JSON presentation input.
// Empty/null/empty-object inputs normalize to (nil, nil, nil).
func ParseAndValidatePresentation(raw []byte) (*ContentPresentation, []byte, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil, nil
	}
	if trimmed[0] != '{' {
		return nil, nil, fmt.Errorf("%w: presentation must be a JSON object", domainext.ErrInvalidManifest)
	}

	var p ContentPresentation
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, nil, fmt.Errorf("%w: invalid presentation JSON: %v", domainext.ErrInvalidManifest, err)
	}

	if len(p.Effects) > MaxContentPageEffects {
		return nil, nil, fmt.Errorf("%w: at most %d page effects are allowed per content item", domainext.ErrInvalidManifest, MaxContentPageEffects)
	}

	seen := make(map[string]struct{}, len(p.Effects))
	normalizedEffects := make([]PresentationEffect, 0, len(p.Effects))
	for i, eff := range p.Effects {
		use := strings.TrimSpace(eff.Use)
		if !ExtensionIDRegex.MatchString(use) {
			return nil, nil, fmt.Errorf("%w: presentation.effects[%d].use %q is not a valid extension id", domainext.ErrInvalidManifest, i, eff.Use)
		}
		if _, dup := seen[use]; dup {
			return nil, nil, fmt.Errorf("%w: duplicate page effect %q", domainext.ErrInvalidManifest, use)
		}
		seen[use] = struct{}{}

		if len(eff.Params) > MaxEffectParamCount {
			return nil, nil, fmt.Errorf("%w: presentation.effects[%d].params exceeds max %d keys", domainext.ErrInvalidManifest, i, MaxEffectParamCount)
		}
		var cleanParams map[string]string
		if len(eff.Params) > 0 {
			cleanParams = make(map[string]string, len(eff.Params))
			for k, v := range eff.Params {
				key := strings.TrimSpace(k)
				if key == "" || len(key) > MaxEffectParamKeyLen {
					return nil, nil, fmt.Errorf("%w: presentation.effects[%d].params has invalid key %q", domainext.ErrInvalidManifest, i, k)
				}
				if len(v) > MaxEffectParamValLen {
					return nil, nil, fmt.Errorf("%w: presentation.effects[%d].params.%s exceeds %d bytes", domainext.ErrInvalidManifest, i, key, MaxEffectParamValLen)
				}
				cleanParams[key] = v
			}
		}
		normalizedEffects = append(normalizedEffects, PresentationEffect{
			Use:    use,
			Params: cleanParams,
		})
	}
	p.Effects = normalizedEffects

	if p.Inline != nil {
		css := strings.TrimSpace(p.Inline.CSS)
		js := strings.TrimSpace(p.Inline.JS)
		if len(css) > MaxInlineCodeBytes {
			return nil, nil, fmt.Errorf("%w: presentation.inline.css exceeds %d bytes", domainext.ErrLimitExceeded, MaxInlineCodeBytes)
		}
		if len(js) > MaxInlineCodeBytes {
			return nil, nil, fmt.Errorf("%w: presentation.inline.js exceeds %d bytes", domainext.ErrLimitExceeded, MaxInlineCodeBytes)
		}
		if css == "" && js == "" {
			p.Inline = nil
		} else {
			p.Inline = &PresentationInline{CSS: css, JS: js}
		}
	}

	if len(p.Effects) == 0 && p.Inline == nil {
		return nil, nil, nil
	}

	encoded, err := json.Marshal(p)
	if err != nil {
		return nil, nil, err
	}
	return &p, encoded, nil
}

// ExtractPresentationEffectIDs returns unique valid extension IDs listed in presentation.effects.
func ExtractPresentationEffectIDs(raw []byte) []string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var p ContentPresentation
	if err := json.Unmarshal(trimmed, &p); err != nil || len(p.Effects) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(p.Effects))
	ids := make([]string, 0, len(p.Effects))
	for _, eff := range p.Effects {
		use := strings.TrimSpace(eff.Use)
		if !ExtensionIDRegex.MatchString(use) {
			continue
		}
		if _, ok := seen[use]; ok {
			continue
		}
		seen[use] = struct{}{}
		ids = append(ids, use)
		if len(ids) >= MaxContentPageEffects {
			break
		}
	}
	return ids
}

func extractInlineJS(raw []byte) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var p ContentPresentation
	if err := json.Unmarshal(trimmed, &p); err != nil || p.Inline == nil {
		return ""
	}
	return strings.TrimSpace(p.Inline.JS)
}

// ValidatePresentationForSave validates presentation JSON and enforces developer-mode gating on inline JS.
// Non-developer modes may keep existing inline.js unchanged or clear it, but cannot add or modify inline.js.
func (s *Service) ValidatePresentationForSave(ctx context.Context, raw []byte, existingRaw []byte) ([]byte, error) {
	parsed, normalized, err := ParseAndValidatePresentation(raw)
	if err != nil {
		return nil, err
	}
	newJS := ""
	if parsed != nil && parsed.Inline != nil {
		newJS = parsed.Inline.JS
	}
	oldJS := extractInlineJS(existingRaw)
	if newJS != "" && newJS != oldJS {
		settings, err := s.GetSettings(ctx)
		if err != nil {
			return nil, err
		}
		if settings.Mode != domainext.ModeDeveloper {
			return nil, domainext.ErrModeRestricted
		}
	}
	return normalized, nil
}

// ResolveForContent merges markdown `::: ext` block references and `presentation.effects`
// page-effect references, resolving enabled extensions and enforcing kind matching.
func (s *Service) ResolveForContent(ctx context.Context, markdown string, presentation []byte) ([]ResolvedExtensionRef, error) {
	blockIDs := ExtractReferencedExtIDs(markdown)
	effectIDs := ExtractPresentationEffectIDs(presentation)
	if len(blockIDs) == 0 && len(effectIDs) == 0 {
		return nil, nil
	}

	blockSet := make(map[string]struct{}, len(blockIDs))
	effectSet := make(map[string]struct{}, len(effectIDs))
	combined := make([]string, 0, len(blockIDs)+len(effectIDs))
	seen := make(map[string]struct{}, len(blockIDs)+len(effectIDs))

	for _, id := range blockIDs {
		blockSet[id] = struct{}{}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			combined = append(combined, id)
		}
	}
	for _, id := range effectIDs {
		effectSet[id] = struct{}{}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			combined = append(combined, id)
		}
	}

	resolved, err := s.ResolveEnabledByIDs(ctx, combined)
	if err != nil {
		return nil, err
	}
	if len(resolved) == 0 {
		return nil, nil
	}

	out := make([]ResolvedExtensionRef, 0, len(resolved))
	for _, ref := range resolved {
		_, wantedBlock := blockSet[ref.ID]
		_, wantedEffect := effectSet[ref.ID]
		if (wantedBlock && ref.Kind == "block") || (wantedEffect && ref.Kind == "page-effect") {
			out = append(out, ref)
		}
	}
	return out, nil
}
