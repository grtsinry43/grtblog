package media

import (
	"bytes"
	"encoding/json"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	markdownImageRe = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	htmlImageRe     = regexp.MustCompile(`(?i)<img\s+[^>]*src=["']([^"']+)["'][^>]*>`)
)

// extractContentImageURLs 从 Markdown 正文、HTML <img> 标签与附加封面/配图字段中提取去重后的图片 URL 列表。
func extractContentImageURLs(content string, extraImages string) []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(raw string) {
		u := strings.TrimSpace(raw)
		u = strings.TrimPrefix(u, "<")
		u = strings.TrimSuffix(u, ">")
		if u == "" {
			return
		}
		if _, ok := seen[u]; ok {
			return
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}

	for _, match := range markdownImageRe.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			add(match[1])
		}
	}
	for _, match := range htmlImageRe.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			add(match[1])
		}
	}
	for _, line := range strings.FieldsFunc(extraImages, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ','
	}) {
		add(line)
	}
	return out
}

// normalizeReferencedUploadPaths 将正则提取出的 /uploads/... 字符串规范化为可能匹配 upload_file.path 的候选集合。
func normalizeReferencedUploadPaths(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	// 去除末尾常见标点（如 Markdown 括号/逗号残留）
	trimmed = strings.TrimRight(trimmed, ",.;:!?) ]}'\"")
	if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	const prefix = "/uploads"
	if !strings.HasPrefix(trimmed, prefix+"/") {
		return nil
	}
	stored := strings.TrimPrefix(trimmed, prefix)
	candidates := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)
	add := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" || !strings.HasPrefix(p, "/") {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		candidates = append(candidates, p)
	}

	addWithThumb := func(p string) {
		add(p)
		thumbPrefix := "/" + thumbnailDir + "/"
		if strings.HasPrefix(p, thumbPrefix) {
			add("/" + strings.TrimPrefix(p, thumbPrefix))
		}
	}

	addWithThumb(stored)
	if unescaped, err := url.PathUnescape(stored); err == nil && unescaped != stored {
		addWithThumb(unescaped)
	}
	return candidates
}

// extractLocalUploadStoredPath 从相对路径或完整 URL 中提取本站 /uploads 下的 storedPath（不含 /uploads 前缀）。
// 外链或缩略图路径返回 ("", false)。
func extractLocalUploadStoredPath(rawURL string) (string, bool) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", false
	}

	var pathPart string
	if strings.HasPrefix(trimmed, "/uploads/") {
		pathPart = trimmed
	} else if parsed, err := url.Parse(trimmed); err == nil && strings.HasPrefix(parsed.Path, "/uploads/") {
		pathPart = parsed.Path
	} else {
		return "", false
	}

	if idx := strings.IndexAny(pathPart, "?#"); idx >= 0 {
		pathPart = pathPart[:idx]
	}
	stored := strings.TrimPrefix(pathPart, "/uploads")
	if unescaped, err := url.PathUnescape(stored); err == nil && unescaped != "" {
		stored = unescaped
	}
	if stored == "" || !strings.HasPrefix(stored, "/") {
		return "", false
	}
	if strings.HasPrefix(stored, "/"+thumbnailDir+"/") {
		return "", false
	}
	return stored, true
}

func normalizeExtImageKey(rawURL string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Path != "" && strings.HasPrefix(parsed.Path, "/uploads/") {
		p := parsed.Path
		if unescaped, uerr := url.PathUnescape(p); uerr == nil && unescaped != "" {
			p = unescaped
		}
		return p
	}
	if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}
	if unescaped, err := url.PathUnescape(trimmed); err == nil && unescaped != "" {
		return unescaped
	}
	return trimmed
}

// EnrichContentExtInfo 对文章/手记/页面的 ext_info 执行无损补全：
// - 保留 ext_info 中除 images 外的全部字段（如 moment 氛围、联合注册表等）
// - 对本站 /uploads/... 图片从本地磁盘补全 width、height、color 及 thumbnail（缺缩略图时自动生成）
// - 保留外链图片已有条目，不主动发起外网请求
func (s *Service) EnrichContentExtInfo(content string, extraImage string, rawExtInfo []byte, forceRefreshLocal bool) ([]byte, bool, int) {
	root := make(map[string]any)
	if len(bytes.TrimSpace(rawExtInfo)) > 0 {
		if err := json.Unmarshal(rawExtInfo, &root); err != nil {
			// 非合法 JSON 对象时直接原样返回，避免破坏未知数据
			return rawExtInfo, false, 0
		}
	}

	existingByID := make(map[string]map[string]any)
	existingByNorm := make(map[string]map[string]any)
	var existingOrder []map[string]any

	if rawImages, ok := root["images"].([]any); ok {
		for _, elem := range rawImages {
			item, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			idStr, _ := item["id"].(string)
			idStr = strings.TrimSpace(idStr)
			if idStr == "" {
				continue
			}
			cloned := cloneAnyMap(item)
			cloned["id"] = idStr
			existingOrder = append(existingOrder, cloned)
			existingByID[idStr] = cloned
			if norm := normalizeExtImageKey(idStr); norm != "" {
				existingByNorm[norm] = cloned
			}
		}
	}

	urls := extractContentImageURLs(content, extraImage)
	if len(urls) == 0 && len(existingOrder) == 0 {
		return rawExtInfo, false, 0
	}

	resultImages := make([]map[string]any, 0, len(urls)+len(existingOrder))
	addedKeys := make(map[string]struct{}, len(urls)+len(existingOrder))
	enrichedCount := 0

	processItem := func(targetURL string, base map[string]any) map[string]any {
		item := cloneAnyMap(base)
		if item == nil {
			item = make(map[string]any)
		}
		item["id"] = targetURL

		storedPath, isLocal := extractLocalUploadStoredPath(targetURL)
		if !isLocal {
			return item
		}

		diskPath := s.diskPathFromStored(storedPath)
		if !fileExists(diskPath) {
			return item
		}

		curW := toPositiveInt(item["width"])
		curH := toPositiveInt(item["height"])
		curColor, _ := item["color"].(string)
		curThumb, _ := item["thumbnail"].(string)

		canThumb := isDecodableImageExt(storedPath)
		thumbValid := false
		if canThumb && strings.HasPrefix(curThumb, "/uploads/") {
			thumbDisk := s.diskPathFromStored(strings.TrimPrefix(curThumb, "/uploads"))
			thumbValid = fileExists(thumbDisk)
		}

		needsMeta := forceRefreshLocal || curW == 0 || curH == 0 || strings.TrimSpace(curColor) == "" || (canThumb && !thumbValid)
		if !needsMeta {
			return item
		}

		if canThumb {
			thumbURL, meta := s.processImage(diskPath, storedPath, true, false)
			updated := false
			if meta != nil {
				if meta.Width > 0 && (forceRefreshLocal || curW == 0) {
					item["width"] = meta.Width
					updated = true
				}
				if meta.Height > 0 && (forceRefreshLocal || curH == 0) {
					item["height"] = meta.Height
					updated = true
				}
				if meta.DominantColor != "" && (forceRefreshLocal || strings.TrimSpace(curColor) == "") {
					item["color"] = meta.DominantColor
					updated = true
				}
			}
			if thumbURL != "" && (forceRefreshLocal || !thumbValid) {
				item["thumbnail"] = thumbURL
				updated = true
			}
			if updated {
				enrichedCount++
			}
			return item
		}

		// 对于 GIF 等不生成缩略图但可解码的图片，仍尝试补全尺寸与主色调
		if strings.EqualFold(filepath.Ext(storedPath), ".gif") {
			if src, _, err := decodeImageForProcessing(diskPath); err == nil {
				b := src.Bounds()
				updated := false
				if b.Dx() > 0 && (forceRefreshLocal || curW == 0) {
					item["width"] = b.Dx()
					updated = true
				}
				if b.Dy() > 0 && (forceRefreshLocal || curH == 0) {
					item["height"] = b.Dy()
					updated = true
				}
				if c := calcDominantColor(src); c != "" && (forceRefreshLocal || strings.TrimSpace(curColor) == "") {
					item["color"] = c
					updated = true
				}
				if updated {
					enrichedCount++
				}
			}
		}
		return item
	}

	for _, u := range urls {
		norm := normalizeExtImageKey(u)
		base := existingByID[u]
		if base == nil && norm != "" {
			base = existingByNorm[norm]
		}
		merged := processItem(u, base)
		resultImages = append(resultImages, merged)
		addedKeys[u] = struct{}{}
		if norm != "" {
			addedKeys[norm] = struct{}{}
		}
	}

	// 保留原有 ext_info.images 中未被正则捕获但仍存在的条目（例如自定义组件中的图片）
	for _, oldItem := range existingOrder {
		idStr, _ := oldItem["id"].(string)
		norm := normalizeExtImageKey(idStr)
		if _, ok := addedKeys[idStr]; ok {
			continue
		}
		if norm != "" {
			if _, ok := addedKeys[norm]; ok {
				continue
			}
		}
		merged := processItem(idStr, oldItem)
		resultImages = append(resultImages, merged)
		addedKeys[idStr] = struct{}{}
		if norm != "" {
			addedKeys[norm] = struct{}{}
		}
	}

	if len(resultImages) > 0 {
		root["images"] = resultImages
	}

	nextBytes, err := json.Marshal(root)
	if err != nil {
		return rawExtInfo, false, 0
	}

	if jsonStructurallyEqual(rawExtInfo, nextBytes) {
		return rawExtInfo, false, 0
	}
	return nextBytes, true, enrichedCount
}

func cloneAnyMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func toPositiveInt(v any) int {
	switch n := v.(type) {
	case int:
		if n > 0 {
			return n
		}
	case int64:
		if n > 0 {
			return int(n)
		}
	case float64:
		if n > 0 {
			return int(n)
		}
	}
	return 0
}

func jsonStructurallyEqual(a, b []byte) bool {
	if len(bytes.TrimSpace(a)) == 0 && len(bytes.TrimSpace(b)) == 0 {
		return true
	}
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		return false
	}
	ca, err1 := json.Marshal(va)
	cb, err2 := json.Marshal(vb)
	if err1 != nil || err2 != nil {
		return false
	}
	return bytes.Equal(ca, cb)
}
