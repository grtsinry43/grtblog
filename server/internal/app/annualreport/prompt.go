package annualreport

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	appai "github.com/grtsinry43/grtblog-v2/server/internal/app/ai"
)

const (
	ToneWarm       = "warm"
	ToneAnalytical = "analytical"
	ToneWitty      = "witty"
	TonePoetic     = "poetic"
)

var allowedFocuses = map[string]string{
	"writing":     "创作节奏与内容演化",
	"audience":    "读者流量与阅读趋势",
	"interaction": "评论区共鸣与社区互动",
	"growth":      "个人成长与主题聚焦",
	"outlook":     "来年的创作方向与建议",
}

// NormalizePreferences 校验并规范化站长传入的 AI 定制偏好。
func NormalizePreferences(in AIPreferences) AIPreferences {
	tone := strings.TrimSpace(strings.ToLower(in.Tone))
	switch tone {
	case ToneWarm, ToneAnalytical, ToneWitty, TonePoetic:
	default:
		tone = ToneWarm
	}

	seen := make(map[string]struct{}, len(in.Focuses))
	focuses := make([]string, 0, len(in.Focuses))
	for _, raw := range in.Focuses {
		f := strings.TrimSpace(strings.ToLower(raw))
		if _, ok := allowedFocuses[f]; !ok {
			continue
		}
		if _, dup := seen[f]; dup {
			continue
		}
		seen[f] = struct{}{}
		focuses = append(focuses, f)
	}
	if len(focuses) == 0 {
		focuses = []string{"writing", "interaction", "outlook"}
	}

	note := strings.TrimSpace(in.OwnerNote)
	if utf8.RuneCountInString(note) > 300 {
		note = string([]rune(note)[:300])
	}

	modelRecordID := in.ModelRecordID
	if modelRecordID < 0 {
		modelRecordID = 0
	}

	return AIPreferences{
		ModelRecordID: modelRecordID,
		Tone:          tone,
		Focuses:       focuses,
		OwnerNote:     note,
	}
}

func toneInstruction(tone string) string {
	switch tone {
	case ToneAnalytical:
		return "冷静克制、数据驱动、像资深专栏主编做年度复盘，少煽情、重洞察与可执行判断"
	case ToneWitty:
		return "轻松幽默、带点自嘲和独立博客老友聊天的温度，但不油腻、不编造数据"
	case TonePoetic:
		return "温润有画面感、像写给一年时光的散文信，克制留白、拒绝空洞鸡汤"
	default:
		return "真诚温暖、有独立博客创作者的人情味，结合真实数据娓娓道来，不打官腔"
	}
}

// BuildSystemPrompt 根据站长定制偏好构建年度总结 System Prompt。
func BuildSystemPrompt(prefs AIPreferences) string {
	focusLabels := make([]string, 0, len(prefs.Focuses))
	for _, f := range prefs.Focuses {
		if label, ok := allowedFocuses[f]; ok {
			focusLabels = append(focusLabels, label)
		}
	}

	return fmt.Sprintf(`你是一位懂独立中文博客的专栏主编与年度回顾撰稿人，正在为站长撰写一份完整、有纵深的「年度运营与创作总结」。
请严格基于提供的真实统计数据与精选内容样本撰写，绝不编造数字、文章标题或评论内容。若某些维度数据较少，请坦诚自然地描述，不要硬夸。

文风要求：%s。
重点关注维度：%s。

请严格输出合法 JSON（不要输出任何 Markdown 代码块包裹或额外说明），字段顺序与约束如下：
{
  "opening": "卷首寄语，120~180字，先定调这一年的整体氛围，再引出最打动人的核心变化（放第一个字段以便流式展示）",
  "yearKeywords": ["3~5个精准凝练的年度关键词，每个2~6字"],
  "writingNarrative": "创作节奏与年度复盘，220~320字，结合全年发文/字数、月度起伏、写作时段习惯（如深夜创作）与同比变化展开有深度的回顾",
  "themeEvolution": "内容版图与主题演化，200~300字，结合分类、高频标签、代表性热门文章与手记/思考样本，梳理这一年站长关注点的聚焦与变化",
  "audienceResonance": "读者共鸣与社区温度，180~260字，结合 PV/UV、评论互动、活跃读者、新增友链与评论区真实声音展开分析",
  "highlights": [
    {"title": "高光标题（引用真实文章/手记/月份/数据亮点，<=22字）", "note": "60~100字细腻有温度的点评，讲清楚为什么它值得被记住"}
  ],
  "nextYearOutlook": ["4~5条具体、贴合站长现有风格的来年创作或运营建议，每条<=55字"],
  "closing": "年度结语，40~80字，自然有力地为这一年画上句点"
}
其中 highlights 提供 3~5 条。`, toneInstruction(prefs.Tone), strings.Join(focusLabels, "、"))
}

// BuildAIContextSnapshot 将年度精确统计、精选内容样本与站长寄语拼装为富上下文文本。
func BuildAIContextSnapshot(
	data DeterministicData,
	prefs AIPreferences,
	articles []contentSample,
	moments []contentSample,
	thinkings []string,
	comments []commentSample,
) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "## %d 年度博客运营数据快照\n", data.Year)
	fmt.Fprintf(&sb, "- 发布文章：%d 篇；手记：%d 篇；思考：%d 条；独立页面：%d 个\n",
		data.Overview.Articles, data.Overview.Moments, data.Overview.Thinkings, data.Overview.Pages)
	fmt.Fprintf(&sb, "- 全年创作总字数：%d 字；活跃创作天数：%d 天；最高产月份：%d 月\n",
		data.Overview.TotalWords, data.Overview.ActiveDays, data.MostActiveMonth)
	if data.Overview.PeakPublishHour >= 0 {
		fmt.Fprintf(&sb, "- 最高频写作时段：%02d:00；深夜创作（23:00-04:59）：%d 次\n",
			data.Overview.PeakPublishHour, data.Overview.LateNightPosts)
	}
	fmt.Fprintf(&sb, "- 全年访问：PV %d / UV %d；新增评论：%d 条；获赞：%d 次；新增友链：%d 个\n",
		data.Overview.TotalPV, data.Overview.TotalUV, data.Overview.TotalComments, data.Overview.TotalLikes, data.Overview.NewFriendLinks)

	if data.YoY.HasPreviousYear {
		fmt.Fprintf(&sb, "- 与 %d 年同比：文章 %+d、手记 %+d、总字数 %+d、PV %+d、评论 %+d\n",
			data.YoY.PreviousYear,
			data.YoY.Articles.Diff,
			data.YoY.Moments.Diff,
			data.YoY.TotalWords.Diff,
			data.YoY.TotalPV.Diff,
			data.YoY.TotalComments.Diff,
		)
	}

	if len(data.TopCategories) > 0 {
		parts := make([]string, 0, len(data.TopCategories))
		for _, item := range data.TopCategories {
			parts = append(parts, fmt.Sprintf("%s(%d)", item.Name, item.Count))
		}
		fmt.Fprintf(&sb, "- 主要分类：%s\n", strings.Join(parts, "、"))
	}
	if len(data.TopTags) > 0 {
		parts := make([]string, 0, len(data.TopTags))
		for _, item := range data.TopTags {
			parts = append(parts, fmt.Sprintf("%s(%d)", item.Name, item.Count))
		}
		fmt.Fprintf(&sb, "- 高频标签：%s\n", strings.Join(parts, "、"))
	}

	sb.WriteString("\n## 月度节奏（1~12月：发文+手记+思考 / 字数 / PV / 评论）\n")
	for _, m := range data.Monthly {
		totalPosts := m.Articles + m.Moments + m.Thinkings
		if totalPosts == 0 && m.PV == 0 && m.Comments == 0 {
			continue
		}
		fmt.Fprintf(&sb, "- %02d月：创作 %d 条（文章%d/手记%d/思考%d），%d 字，PV %d，评论 %d\n",
			m.Month, totalPosts, m.Articles, m.Moments, m.Thinkings, m.Words, m.PV, m.Comments)
	}

	if data.LongestArticle != nil {
		fmt.Fprintf(&sb, "\n## 年度最长文章\n- 《%s》（%d 字，%d 阅读）\n",
			data.LongestArticle.Title, data.LongestArticle.Words, data.LongestArticle.Views)
	}

	if len(articles) > 0 {
		sb.WriteString("\n## 年度代表性热门文章样本\n")
		for _, a := range articles {
			summary := clipRunes(strings.TrimSpace(a.Summary), 120)
			if summary != "" {
				fmt.Fprintf(&sb, "- [%02d月] 《%s》（%d 阅读）：%s\n", a.Month, a.Title, a.Views, summary)
			} else {
				fmt.Fprintf(&sb, "- [%02d月] 《%s》（%d 阅读）\n", a.Month, a.Title, a.Views)
			}
		}
	}

	if len(moments) > 0 {
		sb.WriteString("\n## 各阶段代表性手记样本\n")
		for _, m := range moments {
			summary := clipRunes(strings.TrimSpace(m.Summary), 100)
			if summary != "" {
				fmt.Fprintf(&sb, "- [%02d月] 《%s》：%s\n", m.Month, m.Title, summary)
			} else {
				fmt.Fprintf(&sb, "- [%02d月] 《%s》\n", m.Month, m.Title)
			}
		}
	}

	if len(thinkings) > 0 {
		sb.WriteString("\n## 思考片段摘录\n")
		for _, t := range thinkings {
			fmt.Fprintf(&sb, "- %s\n", clipRunes(strings.TrimSpace(t), 90))
		}
	}

	if len(data.TopCommenters) > 0 {
		parts := make([]string, 0, len(data.TopCommenters))
		for _, c := range data.TopCommenters {
			parts = append(parts, fmt.Sprintf("%s(%d条)", c.NickName, c.Count))
		}
		fmt.Fprintf(&sb, "\n## 年度活跃读者\n- %s\n", strings.Join(parts, "、"))
	}

	if len(comments) > 0 {
		sb.WriteString("\n## 精选读者评论摘录\n")
		for _, c := range comments {
			fmt.Fprintf(&sb, "- %s：%s\n", c.NickName, clipRunes(strings.TrimSpace(c.Content), 90))
		}
	}

	if prefs.OwnerNote != "" {
		fmt.Fprintf(&sb, "\n## 站长补充说明 / 年度背景\n%s\n", prefs.OwnerNote)
	}

	return sb.String()
}

// ParseAIReportResult 解析并清洗 AI 返回的结构化年度报告 JSON。
func ParseAIReportResult(rawContent string) (*AIReportResult, error) {
	raw := appai.ExtractJSON(rawContent)
	if raw == "" {
		return nil, fmt.Errorf("empty ai annual report response")
	}
	var parsed AIReportResult
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, fmt.Errorf("parse ai annual report: %w", err)
	}

	parsed.Opening = strings.TrimSpace(parsed.Opening)
	parsed.WritingNarrative = strings.TrimSpace(parsed.WritingNarrative)
	parsed.ThemeEvolution = strings.TrimSpace(parsed.ThemeEvolution)
	parsed.AudienceResonance = strings.TrimSpace(parsed.AudienceResonance)
	parsed.Closing = strings.TrimSpace(parsed.Closing)

	if parsed.Opening == "" {
		return nil, fmt.Errorf("empty ai annual report opening")
	}

	keywords := make([]string, 0, 5)
	for _, kw := range parsed.YearKeywords {
		trimmed := strings.TrimSpace(kw)
		if trimmed == "" {
			continue
		}
		keywords = append(keywords, trimmed)
		if len(keywords) >= 5 {
			break
		}
	}
	parsed.YearKeywords = keywords

	highlights := make([]AIHighlightNote, 0, 5)
	for _, h := range parsed.Highlights {
		title := strings.TrimSpace(h.Title)
		note := strings.TrimSpace(h.Note)
		if title == "" || note == "" {
			continue
		}
		highlights = append(highlights, AIHighlightNote{Title: title, Note: note})
		if len(highlights) >= 5 {
			break
		}
	}
	parsed.Highlights = highlights

	outlook := make([]string, 0, 5)
	for _, item := range parsed.NextYearOutlook {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		outlook = append(outlook, trimmed)
		if len(outlook) >= 5 {
			break
		}
	}
	parsed.NextYearOutlook = outlook

	return &parsed, nil
}

// ComputeYoYDelta 计算两个周期指标的差值与同比百分比。
func ComputeYoYDelta(current, previous int64) YoYDelta {
	delta := YoYDelta{
		Current:  current,
		Previous: previous,
		Diff:     current - previous,
	}
	if previous > 0 {
		pct := float64(current-previous) * 100.0 / float64(previous)
		// 保留一位小数
		rounded := float64(int64(pct*10+0.5)) / 10
		if pct < 0 {
			rounded = float64(int64(pct*10-0.5)) / 10
		}
		delta.Percent = &rounded
	}
	return delta
}

func clipRunes(s string, maxRunes int) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "…"
}
