package annualreport

import "time"

// OverviewMetrics 年度核心总览指标。
type OverviewMetrics struct {
	Articles        int64 `json:"articles"`
	Moments         int64 `json:"moments"`
	Thinkings       int64 `json:"thinkings"`
	Pages           int64 `json:"pages"`
	TotalWords      int64 `json:"totalWords"`
	TotalPV         int64 `json:"totalPV"`
	TotalUV         int64 `json:"totalUV"`
	TotalComments   int64 `json:"totalComments"`
	TotalLikes      int64 `json:"totalLikes"`
	NewFriendLinks  int64 `json:"newFriendLinks"`
	ActiveDays      int64 `json:"activeDays"`
	PeakPublishHour int   `json:"peakPublishHour"` // 0-23, -1 表示无创作记录
	LateNightPosts  int64 `json:"lateNightPosts"`  // 23:00-04:59 发布条数
}

// YoYDelta 单项指标同比变化。
type YoYDelta struct {
	Current  int64    `json:"current"`
	Previous int64    `json:"previous"`
	Diff     int64    `json:"diff"`
	Percent  *float64 `json:"percent,omitempty"` // 上年为 0 时为 nil
}

// YoYComparison 年度同比对比。
type YoYComparison struct {
	HasPreviousYear bool     `json:"hasPreviousYear"`
	PreviousYear    int      `json:"previousYear"`
	Articles        YoYDelta `json:"articles"`
	Moments         YoYDelta `json:"moments"`
	TotalWords      YoYDelta `json:"totalWords"`
	TotalPV         YoYDelta `json:"totalPV"`
	TotalComments   YoYDelta `json:"totalComments"`
}

// MonthlyPoint 12 个月维度的创作与访问趋势点。
type MonthlyPoint struct {
	Month     int   `json:"month"` // 1-12
	Articles  int64 `json:"articles"`
	Moments   int64 `json:"moments"`
	Thinkings int64 `json:"thinkings"`
	Words     int64 `json:"words"`
	PV        int64 `json:"pv"`
	UV        int64 `json:"uv"`
	Comments  int64 `json:"comments"`
}

// HourlyPoint 24 小时创作节律分布点。
type HourlyPoint struct {
	Hour  int   `json:"hour"` // 0-23
	Count int64 `json:"count"`
}

// DistributionItem 分类/专栏/标签分布项。
type DistributionItem struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// ContentHighlight 年度代表性内容条目（热门文章/手记/最长文章）。
type ContentHighlight struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	ShortURL  string    `json:"shortUrl"`
	Type      string    `json:"type"` // "article" | "moment"
	Views     int64     `json:"views"`
	Likes     int64     `json:"likes"`
	Comments  int64     `json:"comments"`
	Words     int64     `json:"words"`
	CreatedAt time.Time `json:"createdAt"`
}

// CommenterHighlight 年度活跃读者条目。
type CommenterHighlight struct {
	NickName string `json:"nickName"`
	Count    int64  `json:"count"`
}

// DeterministicData 某自然年的完整确定性运营统计数据。
type DeterministicData struct {
	Year            int                  `json:"year"`
	GeneratedAt     time.Time            `json:"generatedAt"`
	Overview        OverviewMetrics      `json:"overview"`
	YoY             YoYComparison        `json:"yoy"`
	Monthly         []MonthlyPoint       `json:"monthly"`
	HourlyRhythm    []HourlyPoint        `json:"hourlyRhythm"`
	TopCategories   []DistributionItem   `json:"topCategories"`
	TopColumns      []DistributionItem   `json:"topColumns"`
	TopTags         []DistributionItem   `json:"topTags"`
	TopArticles     []ContentHighlight   `json:"topArticles"`
	TopMoments      []ContentHighlight   `json:"topMoments"`
	LongestArticle  *ContentHighlight    `json:"longestArticle,omitempty"`
	MostActiveMonth int                  `json:"mostActiveMonth"` // 1-12, 0 表示无创作
	TopCommenters   []CommenterHighlight `json:"topCommenters"`
}

// AIPreferences 站长定制 AI 年度总结的偏好参数。
type AIPreferences struct {
	ModelRecordID int64    `json:"modelRecordId,omitempty"` // 选中的 ai_model.id（可选）
	Tone          string   `json:"tone"`                    // "warm" | "analytical" | "witty" | "poetic"
	Focuses       []string `json:"focuses"`                 // ["writing", "audience", "interaction", "growth", "outlook"]
	OwnerNote     string   `json:"ownerNote"`               // 站长补充寄语/背景说明（可选，最多 300 字）
}

// AIModelOption 供站长选择的已启用 AI 模型。
type AIModelOption struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	ModelID      string `json:"modelId"`
	ProviderName string `json:"providerName"`
}

// AIHighlightNote AI 对单条代表性内容/高光时刻的点评。
type AIHighlightNote struct {
	Title string `json:"title"`
	Note  string `json:"note"`
}

// AIReportResult AI 生成的结构化年度叙事报告。
type AIReportResult struct {
	YearKeywords      []string          `json:"yearKeywords"`
	Opening           string            `json:"opening"`
	WritingNarrative  string            `json:"writingNarrative"`
	ThemeEvolution    string            `json:"themeEvolution"`
	AudienceResonance string            `json:"audienceResonance"`
	Highlights        []AIHighlightNote `json:"highlights"`
	NextYearOutlook   []string          `json:"nextYearOutlook"`
	Closing           string            `json:"closing"`
}

// StoredAIReport 持久化在 PostgreSQL 中的 AI 年度报告记录。
type StoredAIReport struct {
	Year           int            `json:"year"`
	Preferences    AIPreferences  `json:"preferences"`
	Report         AIReportResult `json:"report"`
	ModelID        string         `json:"modelId"`
	ProviderName   string         `json:"providerName"`
	DataSnapshotAt time.Time      `json:"dataSnapshotAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

// AIJobStatus 表示当前年份后台 AI 生成任务的运行状态。
type AIJobStatus struct {
	Status  string `json:"status"`
	Stage   string `json:"stage,omitempty"`
	Message string `json:"message,omitempty"`
	Partial string `json:"partial,omitempty"`
	Error   string `json:"error,omitempty"`
}

// AnnualReportResponse 年度总结页面完整聚合返回。
type AnnualReportResponse struct {
	Year        int               `json:"year"`
	AIAvailable bool              `json:"aiAvailable"`
	AIModels    []AIModelOption   `json:"aiModels"`
	Data        DeterministicData `json:"data"`
	AIReport    *StoredAIReport   `json:"aiReport,omitempty"`
	AIJob       *AIJobStatus      `json:"aiJob,omitempty"`
}

// contentSample 供 AI 富上下文使用的精选内容样本（不直接暴露给前端 API）。
type contentSample struct {
	Title   string
	Summary string
	Month   int
	Views   int64
}

type commentSample struct {
	NickName string
	Content  string
}
