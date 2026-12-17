package annualreport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	appai "github.com/grtsinry43/grtblog-v2/server/internal/app/ai"
	"github.com/grtsinry43/grtblog-v2/server/internal/infra/persistence/model"
)

const (
	currentYearCacheTTL    = 10 * time.Minute
	historicalYearCacheTTL = 24 * time.Hour
)

// AIService 定义年度总结所需的最小 AI 能力接口，便于解耦与测试。
type AIService interface {
	IsAnnualReportAIAvailable(ctx context.Context) bool
	ListActiveModels(ctx context.Context) ([]appai.ActiveModelOption, error)
	StreamStructuredJSON(
		ctx context.Context,
		modelRecordID int64,
		systemPrompt string,
		userPrompt string,
		streamFieldKey string,
		temperature float64,
		onField func(partial string) error,
	) (rawContent string, modelID string, providerName string, err error)
}

type Service struct {
	db          *gorm.DB
	redis       *redis.Client
	redisPrefix string
	aiSvc       AIService
	jobs        *appai.AsyncJobHub[*StoredAIReport]
}

func NewService(db *gorm.DB, redisClient *redis.Client, redisPrefix string, aiSvc AIService) *Service {
	return &Service{
		db:          db,
		redis:       redisClient,
		redisPrefix: redisPrefix,
		aiSvc:       aiSvc,
		jobs:        appai.NewAsyncJobHub[*StoredAIReport](),
	}
}

func jobKey(year int) string {
	return fmt.Sprintf("annual:%d", year)
}

// ValidateYear 校验年份合法性，避免异常大跨度查询。
func ValidateYear(year int) error {
	maxYear := time.Now().Year() + 1
	if year < 2000 || year > maxYear {
		return fmt.Errorf("invalid year: %d", year)
	}
	return nil
}

// ListAvailableYears 返回存在创作或访问数据的所有年份（倒序，默认包含当前年份）。
func (s *Service) ListAvailableYears(ctx context.Context) ([]int, error) {
	yearSet := map[int]struct{}{
		time.Now().Year(): {},
	}

	var years []int
	query := `
		SELECT DISTINCT y FROM (
			SELECT EXTRACT(YEAR FROM created_at)::int AS y FROM article WHERE deleted_at IS NULL AND is_published = true
			UNION
			SELECT EXTRACT(YEAR FROM created_at)::int AS y FROM moment WHERE deleted_at IS NULL AND is_published = true
			UNION
			SELECT EXTRACT(YEAR FROM created_at)::int AS y FROM thinking
			UNION
			SELECT EXTRACT(YEAR FROM hour_bucket)::int AS y FROM analytics_content_hourly
			UNION
			SELECT year AS y FROM annual_report
		) t
		WHERE y IS NOT NULL AND y >= 2000
		ORDER BY y DESC
	`
	if err := s.db.WithContext(ctx).Raw(query).Scan(&years).Error; err != nil {
		return nil, fmt.Errorf("list available years: %w", err)
	}
	for _, y := range years {
		yearSet[y] = struct{}{}
	}

	result := make([]int, 0, len(yearSet))
	for y := range yearSet {
		result = append(result, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(result)))
	return result, nil
}

// GetAnnualReport 返回某自然年的确定性运营统计数据 + 已持久化的 AI 报告（如有）。
func (s *Service) GetAnnualReport(ctx context.Context, year int) (*AnnualReportResponse, error) {
	if err := ValidateYear(year); err != nil {
		return nil, err
	}

	data, err := s.getOrComputeDeterministicData(ctx, year)
	if err != nil {
		return nil, err
	}

	stored, err := s.getStoredAIReport(ctx, year)
	if err != nil {
		return nil, err
	}

	aiModels := []AIModelOption{}
	aiAvailable := false
	if s.aiSvc != nil {
		if list, listErr := s.aiSvc.ListActiveModels(ctx); listErr == nil && len(list) > 0 {
			aiAvailable = true
			aiModels = make([]AIModelOption, 0, len(list))
			for _, m := range list {
				aiModels = append(aiModels, AIModelOption{
					ID:           m.ID,
					Name:         m.Name,
					ModelID:      m.ModelID,
					ProviderName: m.ProviderName,
				})
			}
		}
	}

	var aiJob *AIJobStatus
	if st := s.jobs.GetStatus(jobKey(year)); st.Status == appai.JobStatusRunning {
		aiJob = &AIJobStatus{
			Status:  st.Status,
			Stage:   st.Stage,
			Message: st.Message,
			Partial: st.Partial,
			Error:   st.Error,
		}
	}

	return &AnnualReportResponse{
		Year:        year,
		AIAvailable: aiAvailable,
		AIModels:    aiModels,
		Data:        *data,
		AIReport:    stored,
		AIJob:       aiJob,
	}, nil
}

// StartOrAttachAIJob 在后台独立协程中启动年度 AI 报告生成，前端仅通过返回的 channel 观察进度。
func (s *Service) StartOrAttachAIJob(
	year int,
	rawPrefs AIPreferences,
) (appai.JobStatus, <-chan appai.JobEvent[*StoredAIReport], func(), error) {
	if err := ValidateYear(year); err != nil {
		return appai.JobStatus{}, nil, nil, err
	}
	if s.aiSvc == nil || !s.aiSvc.IsAnnualReportAIAvailable(context.Background()) {
		return appai.JobStatus{}, nil, nil, errors.New("AI 服务未启用或未配置可用模型")
	}

	prefs := NormalizePreferences(rawPrefs)
	snap, events, unsub := s.jobs.StartOrAttach(jobKey(year), 3*time.Minute, func(ctx context.Context, reporter *appai.JobReporter[*StoredAIReport]) (*StoredAIReport, error) {
		reporter.SetStage("collecting", fmt.Sprintf("正在整理 %d 年运营数据与精选内容样本…", year))
		data, err := s.getOrComputeDeterministicData(ctx, year)
		if err != nil {
			return nil, err
		}

		start, end := yearBounds(year)
		articles, moments, thinkings, comments, err := s.sampleYearContent(ctx, start, end)
		if err != nil {
			return nil, err
		}

		reporter.SetStage("generating", fmt.Sprintf("后台正在生成 %d 年度定制报告，切页或刷新不会中断…", year))
		systemPrompt := BuildSystemPrompt(prefs)
		userSnapshot := BuildAIContextSnapshot(*data, prefs, articles, moments, thinkings, comments)

		rawContent, modelID, providerName, err := s.aiSvc.StreamStructuredJSON(
			ctx,
			prefs.ModelRecordID,
			systemPrompt,
			userSnapshot,
			"opening",
			0.55,
			func(opening string) error {
				reporter.SetPartial(opening)
				return nil
			},
		)
		if err != nil {
			return nil, err
		}

		parsed, err := ParseAIReportResult(rawContent)
		if err != nil {
			return nil, err
		}

		now := time.Now().UTC()
		stored := &StoredAIReport{
			Year:           year,
			Preferences:    prefs,
			Report:         *parsed,
			ModelID:        modelID,
			ProviderName:   providerName,
			DataSnapshotAt: data.GeneratedAt,
			UpdatedAt:      now,
		}
		if err := s.saveStoredAIReport(ctx, stored); err != nil {
			return nil, err
		}
		return stored, nil
	})
	return snap, events, unsub, nil
}

// AttachAIJob 挂载到指定年份已存在的后台 AI 任务（供页面刷新后自动续接进度）。
func (s *Service) AttachAIJob(year int) (bool, appai.JobStatus, <-chan appai.JobEvent[*StoredAIReport], func(), error) {
	if err := ValidateYear(year); err != nil {
		return false, appai.JobStatus{}, nil, nil, err
	}
	ok, snap, events, unsub := s.jobs.Attach(jobKey(year))
	return ok, snap, events, unsub, nil
}

// GenerateAIReportStream 站长显式同意后触发：采集富上下文 -> 流式调用 AI -> 持久化到 PostgreSQL。
func (s *Service) GenerateAIReportStream(
	ctx context.Context,
	year int,
	rawPrefs AIPreferences,
	onOpening func(opening string) error,
) (*StoredAIReport, error) {
	if err := ValidateYear(year); err != nil {
		return nil, err
	}
	if s.aiSvc == nil || !s.aiSvc.IsAnnualReportAIAvailable(ctx) {
		return nil, errors.New("AI 服务未启用或未配置可用模型")
	}

	prefs := NormalizePreferences(rawPrefs)
	data, err := s.getOrComputeDeterministicData(ctx, year)
	if err != nil {
		return nil, err
	}

	start, end := yearBounds(year)
	articles, moments, thinkings, comments, err := s.sampleYearContent(ctx, start, end)
	if err != nil {
		return nil, err
	}

	systemPrompt := BuildSystemPrompt(prefs)
	userSnapshot := BuildAIContextSnapshot(*data, prefs, articles, moments, thinkings, comments)

	rawContent, modelID, providerName, err := s.aiSvc.StreamStructuredJSON(
		ctx,
		prefs.ModelRecordID,
		systemPrompt,
		userSnapshot,
		"opening",
		0.55,
		onOpening,
	)
	if err != nil {
		return nil, err
	}

	parsed, err := ParseAIReportResult(rawContent)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	stored := &StoredAIReport{
		Year:           year,
		Preferences:    prefs,
		Report:         *parsed,
		ModelID:        modelID,
		ProviderName:   providerName,
		DataSnapshotAt: data.GeneratedAt,
		UpdatedAt:      now,
	}

	if err := s.saveStoredAIReport(ctx, stored); err != nil {
		return nil, err
	}
	return stored, nil
}

// DeleteAIReport 清除某年已持久化的 AI 定制报告（保留纯确定性数据视图）。
func (s *Service) DeleteAIReport(ctx context.Context, year int) error {
	if err := ValidateYear(year); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Where("year = ?", year).Delete(&model.AnnualReport{}).Error
}

func (s *Service) cacheKey(year int) string {
	return fmt.Sprintf("%sadmin:annual_report:data:%d:v1", s.redisPrefix, year)
}

func (s *Service) getOrComputeDeterministicData(ctx context.Context, year int) (*DeterministicData, error) {
	if s.redis != nil {
		if raw, err := s.redis.Get(ctx, s.cacheKey(year)).Bytes(); err == nil && len(raw) > 0 {
			var cached DeterministicData
			if jsonErr := json.Unmarshal(raw, &cached); jsonErr == nil && cached.Year == year {
				return &cached, nil
			}
		}
	}

	data, err := s.computeDeterministicData(ctx, year)
	if err != nil {
		return nil, err
	}

	if s.redis != nil {
		if encoded, err := json.Marshal(data); err == nil {
			ttl := historicalYearCacheTTL
			if year >= time.Now().Year() {
				ttl = currentYearCacheTTL
			}
			_ = s.redis.Set(ctx, s.cacheKey(year), encoded, ttl).Err()
		}
	}
	return data, nil
}

func yearBounds(year int) (time.Time, time.Time) {
	loc := time.Local
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, loc)
	end := start.AddDate(1, 0, 0)
	return start, end
}

func (s *Service) computeDeterministicData(ctx context.Context, year int) (*DeterministicData, error) {
	start, end := yearBounds(year)
	prevStart, prevEnd := yearBounds(year - 1)

	res := &DeterministicData{
		Year:          year,
		GeneratedAt:   time.Now().UTC(),
		Monthly:       make([]MonthlyPoint, 12),
		HourlyRhythm:  make([]HourlyPoint, 24),
		TopCategories: []DistributionItem{},
		TopColumns:    []DistributionItem{},
		TopTags:       []DistributionItem{},
		TopArticles:   []ContentHighlight{},
		TopMoments:    []ContentHighlight{},
		TopCommenters: []CommenterHighlight{},
	}
	for i := 0; i < 12; i++ {
		res.Monthly[i] = MonthlyPoint{Month: i + 1}
	}
	for i := 0; i < 24; i++ {
		res.HourlyRhythm[i] = HourlyPoint{Hour: i}
	}
	res.Overview.PeakPublishHour = -1

	var (
		prevSummary yearBaseSummary
		currSummary yearBaseSummary
	)

	g, gctx := errgroup.WithContext(ctx)

	// 1. 当年核心汇总
	g.Go(func() error {
		sum, err := s.queryYearBaseSummary(gctx, start, end)
		if err != nil {
			return err
		}
		currSummary = sum
		return nil
	})

	// 2. 上一年核心汇总（用于同比）
	g.Go(func() error {
		sum, err := s.queryYearBaseSummary(gctx, prevStart, prevEnd)
		if err != nil {
			return err
		}
		prevSummary = sum
		return nil
	})

	// 3. 当年其他基础指标（pages, likes, friend links, active days）
	g.Go(func() error {
		var pagesCount, likesCount, friendLinksCount, activeDays int64
		if err := s.db.WithContext(gctx).Model(&model.Page{}).
			Where("is_enabled = true AND is_builtin = false AND created_at >= ? AND created_at < ?", start, end).
			Count(&pagesCount).Error; err != nil {
			return err
		}
		if err := s.db.WithContext(gctx).Model(&model.ContentLike{}).
			Where("created_at >= ? AND created_at < ?", start, end).
			Count(&likesCount).Error; err != nil {
			return err
		}
		if err := s.db.WithContext(gctx).Model(&model.FriendLink{}).
			Where("is_active = true AND created_at >= ? AND created_at < ?", start, end).
			Count(&friendLinksCount).Error; err != nil {
			return err
		}
		activeSQL := `
			SELECT COUNT(DISTINCT d) FROM (
				SELECT DATE(created_at) AS d FROM article WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
				UNION
				SELECT DATE(created_at) AS d FROM moment WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
				UNION
				SELECT DATE(created_at) AS d FROM thinking WHERE created_at >= ? AND created_at < ?
			) t
		`
		if err := s.db.WithContext(gctx).Raw(activeSQL, start, end, start, end, start, end).Scan(&activeDays).Error; err != nil {
			return err
		}
		res.Overview.Pages = pagesCount
		res.Overview.TotalLikes = likesCount
		res.Overview.NewFriendLinks = friendLinksCount
		res.Overview.ActiveDays = activeDays
		return nil
	})

	// 4. 12 个月创作、字数、流量与评论趋势
	g.Go(func() error {
		return s.fillMonthlyTrends(gctx, start, end, res.Monthly)
	})

	// 5. 24 小时写作节律
	g.Go(func() error {
		return s.fillHourlyRhythm(gctx, start, end, res.HourlyRhythm, &res.Overview.PeakPublishHour, &res.Overview.LateNightPosts)
	})

	// 6. 分类、专栏、标签分布
	g.Go(func() error {
		cats, err := s.queryYearCategories(gctx, start, end, 6)
		if err != nil {
			return err
		}
		cols, err := s.queryYearColumns(gctx, start, end, 6)
		if err != nil {
			return err
		}
		tags, err := s.queryYearTags(gctx, start, end, 10)
		if err != nil {
			return err
		}
		res.TopCategories = cats
		res.TopColumns = cols
		res.TopTags = tags
		return nil
	})

	// 7. 热门文章/手记与最长文章
	g.Go(func() error {
		topArticles, err := s.queryTopArticles(gctx, start, end, 5)
		if err != nil {
			return err
		}
		topMoments, err := s.queryTopMoments(gctx, start, end, 5)
		if err != nil {
			return err
		}
		longest, err := s.queryLongestArticle(gctx, start, end)
		if err != nil {
			return err
		}
		res.TopArticles = topArticles
		res.TopMoments = topMoments
		res.LongestArticle = longest
		return nil
	})

	// 8. 年度最活跃读者
	g.Go(func() error {
		commenters, err := s.queryTopCommenters(gctx, start, end, 6)
		if err != nil {
			return err
		}
		res.TopCommenters = commenters
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	res.Overview.Articles = currSummary.Articles
	res.Overview.Moments = currSummary.Moments
	res.Overview.Thinkings = currSummary.Thinkings
	res.Overview.TotalWords = currSummary.TotalWords
	res.Overview.TotalPV = currSummary.TotalPV
	res.Overview.TotalUV = currSummary.TotalUV
	res.Overview.TotalComments = currSummary.TotalComments

	// 计算最高产月份
	var maxPosts int64
	for _, m := range res.Monthly {
		total := m.Articles + m.Moments + m.Thinkings
		if total > maxPosts {
			maxPosts = total
			res.MostActiveMonth = m.Month
		}
	}

	// 计算同比
	hasPrev := prevSummary.Articles > 0 || prevSummary.Moments > 0 || prevSummary.Thinkings > 0 || prevSummary.TotalPV > 0 || prevSummary.TotalComments > 0
	res.YoY = YoYComparison{
		HasPreviousYear: hasPrev,
		PreviousYear:    year - 1,
		Articles:        ComputeYoYDelta(currSummary.Articles, prevSummary.Articles),
		Moments:         ComputeYoYDelta(currSummary.Moments, prevSummary.Moments),
		TotalWords:      ComputeYoYDelta(currSummary.TotalWords, prevSummary.TotalWords),
		TotalPV:         ComputeYoYDelta(currSummary.TotalPV, prevSummary.TotalPV),
		TotalComments:   ComputeYoYDelta(currSummary.TotalComments, prevSummary.TotalComments),
	}

	return res, nil
}

type yearBaseSummary struct {
	Articles      int64
	Moments       int64
	Thinkings     int64
	TotalWords    int64
	TotalPV       int64
	TotalUV       int64
	TotalComments int64
}

func (s *Service) queryYearBaseSummary(ctx context.Context, start, end time.Time) (yearBaseSummary, error) {
	var out yearBaseSummary

	type contentAgg struct {
		Count int64 `gorm:"column:cnt"`
		Words int64 `gorm:"column:words"`
	}
	var artAgg, momAgg, thinkAgg contentAgg

	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM article WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
	`, start, end).Scan(&artAgg).Error; err != nil {
		return out, err
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM moment WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
	`, start, end).Scan(&momAgg).Error; err != nil {
		return out, err
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM thinking WHERE created_at >= ? AND created_at < ?
	`, start, end).Scan(&thinkAgg).Error; err != nil {
		return out, err
	}

	var pvuv struct {
		PV int64 `gorm:"column:pv"`
		UV int64 `gorm:"column:uv"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT COALESCE(SUM(pv), 0) AS pv, COALESCE(SUM(uv), 0) AS uv
		FROM analytics_content_hourly WHERE hour_bucket >= ? AND hour_bucket < ?
	`, start, end).Scan(&pvuv).Error; err != nil {
		return out, err
	}

	var commentCount int64
	if err := s.db.WithContext(ctx).Model(&model.Comment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", "approved", start, end).
		Count(&commentCount).Error; err != nil {
		return out, err
	}

	out.Articles = artAgg.Count
	out.Moments = momAgg.Count
	out.Thinkings = thinkAgg.Count
	out.TotalWords = artAgg.Words + momAgg.Words + thinkAgg.Words
	out.TotalPV = pvuv.PV
	out.TotalUV = pvuv.UV
	out.TotalComments = commentCount
	return out, nil
}

func (s *Service) fillMonthlyTrends(ctx context.Context, start, end time.Time, monthly []MonthlyPoint) error {
	type monthRow struct {
		Month int   `gorm:"column:m"`
		Count int64 `gorm:"column:cnt"`
		Words int64 `gorm:"column:words"`
	}

	var artRows, momRows, thinkRows []monthRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(MONTH FROM created_at)::int AS m, COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM article WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
		GROUP BY m
	`, start, end).Scan(&artRows).Error; err != nil {
		return err
	}
	for _, r := range artRows {
		if r.Month >= 1 && r.Month <= 12 {
			monthly[r.Month-1].Articles = r.Count
			monthly[r.Month-1].Words += r.Words
		}
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(MONTH FROM created_at)::int AS m, COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM moment WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
		GROUP BY m
	`, start, end).Scan(&momRows).Error; err != nil {
		return err
	}
	for _, r := range momRows {
		if r.Month >= 1 && r.Month <= 12 {
			monthly[r.Month-1].Moments = r.Count
			monthly[r.Month-1].Words += r.Words
		}
	}

	if err := s.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(MONTH FROM created_at)::int AS m, COUNT(*) AS cnt, COALESCE(SUM(CHAR_LENGTH(content)), 0) AS words
		FROM thinking WHERE created_at >= ? AND created_at < ?
		GROUP BY m
	`, start, end).Scan(&thinkRows).Error; err != nil {
		return err
	}
	for _, r := range thinkRows {
		if r.Month >= 1 && r.Month <= 12 {
			monthly[r.Month-1].Thinkings = r.Count
			monthly[r.Month-1].Words += r.Words
		}
	}

	type pvMonthRow struct {
		Month int   `gorm:"column:m"`
		PV    int64 `gorm:"column:pv"`
		UV    int64 `gorm:"column:uv"`
	}
	var pvRows []pvMonthRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(MONTH FROM hour_bucket)::int AS m, COALESCE(SUM(pv), 0) AS pv, COALESCE(SUM(uv), 0) AS uv
		FROM analytics_content_hourly WHERE hour_bucket >= ? AND hour_bucket < ?
		GROUP BY m
	`, start, end).Scan(&pvRows).Error; err != nil {
		return err
	}
	for _, r := range pvRows {
		if r.Month >= 1 && r.Month <= 12 {
			monthly[r.Month-1].PV = r.PV
			monthly[r.Month-1].UV = r.UV
		}
	}

	var commentRows []monthRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT EXTRACT(MONTH FROM created_at)::int AS m, COUNT(*) AS cnt
		FROM comment WHERE deleted_at IS NULL AND status = 'approved' AND created_at >= ? AND created_at < ?
		GROUP BY m
	`, start, end).Scan(&commentRows).Error; err != nil {
		return err
	}
	for _, r := range commentRows {
		if r.Month >= 1 && r.Month <= 12 {
			monthly[r.Month-1].Comments = r.Count
		}
	}

	return nil
}

func (s *Service) fillHourlyRhythm(
	ctx context.Context,
	start, end time.Time,
	hourly []HourlyPoint,
	peakHour *int,
	lateNightPosts *int64,
) error {
	type hourRow struct {
		Hour  int   `gorm:"column:h"`
		Count int64 `gorm:"column:cnt"`
	}
	var rows []hourRow
	query := `
		SELECT h, COUNT(*) AS cnt FROM (
			SELECT EXTRACT(HOUR FROM created_at)::int AS h FROM article WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
			UNION ALL
			SELECT EXTRACT(HOUR FROM created_at)::int AS h FROM moment WHERE deleted_at IS NULL AND is_published = true AND created_at >= ? AND created_at < ?
			UNION ALL
			SELECT EXTRACT(HOUR FROM created_at)::int AS h FROM thinking WHERE created_at >= ? AND created_at < ?
		) t
		GROUP BY h
	`
	if err := s.db.WithContext(ctx).Raw(query, start, end, start, end, start, end).Scan(&rows).Error; err != nil {
		return err
	}

	var maxCount int64
	var lateCount int64
	bestHour := -1
	for _, r := range rows {
		if r.Hour < 0 || r.Hour > 23 {
			continue
		}
		hourly[r.Hour].Count = r.Count
		if r.Count > maxCount {
			maxCount = r.Count
			bestHour = r.Hour
		}
		if r.Hour == 23 || r.Hour <= 4 {
			lateCount += r.Count
		}
	}
	*peakHour = bestHour
	*lateNightPosts = lateCount
	return nil
}

func (s *Service) queryYearCategories(ctx context.Context, start, end time.Time, limit int) ([]DistributionItem, error) {
	var items []DistributionItem
	err := s.db.WithContext(ctx).Raw(`
		SELECT c.name, COUNT(a.id) AS count
		FROM article a
		JOIN article_category c ON c.id = a.category_id AND c.deleted_at IS NULL
		WHERE a.deleted_at IS NULL AND a.is_published = true AND a.created_at >= ? AND a.created_at < ?
		GROUP BY c.id, c.name
		ORDER BY count DESC, c.name ASC
		LIMIT ?
	`, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []DistributionItem{}
	}
	return items, err
}

func (s *Service) queryYearColumns(ctx context.Context, start, end time.Time, limit int) ([]DistributionItem, error) {
	var items []DistributionItem
	err := s.db.WithContext(ctx).Raw(`
		SELECT c.name, COUNT(m.id) AS count
		FROM moment m
		JOIN moment_column c ON c.id = m.column_id AND c.deleted_at IS NULL
		WHERE m.deleted_at IS NULL AND m.is_published = true AND m.created_at >= ? AND m.created_at < ?
		GROUP BY c.id, c.name
		ORDER BY count DESC, c.name ASC
		LIMIT ?
	`, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []DistributionItem{}
	}
	return items, err
}

func (s *Service) queryYearTags(ctx context.Context, start, end time.Time, limit int) ([]DistributionItem, error) {
	var items []DistributionItem
	err := s.db.WithContext(ctx).Raw(`
		SELECT name, SUM(cnt) AS count FROM (
			SELECT t.name, COUNT(*) AS cnt
			FROM article_tag at
			JOIN article a ON a.id = at.article_id AND a.deleted_at IS NULL AND a.is_published = true
			JOIN tag t ON t.id = at.tag_id AND t.deleted_at IS NULL
			WHERE a.created_at >= ? AND a.created_at < ?
			GROUP BY t.name
			UNION ALL
			SELECT t.name, COUNT(*) AS cnt
			FROM moment_topic mt
			JOIN moment m ON m.id = mt.moment_id AND m.deleted_at IS NULL AND m.is_published = true
			JOIN tag t ON t.id = mt.tag_id AND t.deleted_at IS NULL
			WHERE m.created_at >= ? AND m.created_at < ?
			GROUP BY t.name
		) combined
		GROUP BY name
		ORDER BY count DESC, name ASC
		LIMIT ?
	`, start, end, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []DistributionItem{}
	}
	return items, err
}

func (s *Service) queryTopArticles(ctx context.Context, start, end time.Time, limit int) ([]ContentHighlight, error) {
	var items []ContentHighlight
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			a.id,
			a.title,
			a.short_url,
			'article' AS type,
			COALESCE(am.views, 0) AS views,
			COALESCE(am.likes, 0) AS likes,
			COALESCE(am.comments, 0) AS comments,
			CHAR_LENGTH(a.content) AS words,
			a.created_at
		FROM article a
		LEFT JOIN article_metrics am ON am.article_id = a.id
		WHERE a.deleted_at IS NULL AND a.is_published = true AND a.created_at >= ? AND a.created_at < ?
		ORDER BY COALESCE(am.views, 0) DESC, COALESCE(am.likes, 0) DESC, a.created_at DESC
		LIMIT ?
	`, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []ContentHighlight{}
	}
	return items, err
}

func (s *Service) queryTopMoments(ctx context.Context, start, end time.Time, limit int) ([]ContentHighlight, error) {
	var items []ContentHighlight
	err := s.db.WithContext(ctx).Raw(`
		SELECT
			m.id,
			m.title,
			m.short_url,
			'moment' AS type,
			COALESCE(mm.views, 0) AS views,
			COALESCE(mm.likes, 0) AS likes,
			COALESCE(mm.comments, 0) AS comments,
			CHAR_LENGTH(m.content) AS words,
			m.created_at
		FROM moment m
		LEFT JOIN moment_metrics mm ON mm.moment_id = m.id
		WHERE m.deleted_at IS NULL AND m.is_published = true AND m.created_at >= ? AND m.created_at < ?
		ORDER BY COALESCE(mm.views, 0) DESC, COALESCE(mm.likes, 0) DESC, m.created_at DESC
		LIMIT ?
	`, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []ContentHighlight{}
	}
	return items, err
}

func (s *Service) queryLongestArticle(ctx context.Context, start, end time.Time) (*ContentHighlight, error) {
	var item ContentHighlight
	tx := s.db.WithContext(ctx).Raw(`
		SELECT
			a.id,
			a.title,
			a.short_url,
			'article' AS type,
			COALESCE(am.views, 0) AS views,
			COALESCE(am.likes, 0) AS likes,
			COALESCE(am.comments, 0) AS comments,
			CHAR_LENGTH(a.content) AS words,
			a.created_at
		FROM article a
		LEFT JOIN article_metrics am ON am.article_id = a.id
		WHERE a.deleted_at IS NULL AND a.is_published = true AND a.created_at >= ? AND a.created_at < ?
		ORDER BY CHAR_LENGTH(a.content) DESC, a.created_at DESC
		LIMIT 1
	`, start, end).Scan(&item)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 || item.ID == 0 {
		return nil, nil
	}
	return &item, nil
}

func (s *Service) queryTopCommenters(ctx context.Context, start, end time.Time, limit int) ([]CommenterHighlight, error) {
	var items []CommenterHighlight
	err := s.db.WithContext(ctx).Raw(`
		SELECT nick_name, COUNT(*) AS count
		FROM comment
		WHERE deleted_at IS NULL
			AND status = 'approved'
			AND is_owner = false
			AND TRIM(nick_name) <> ''
			AND created_at >= ? AND created_at < ?
		GROUP BY nick_name
		ORDER BY count DESC, nick_name ASC
		LIMIT ?
	`, start, end, limit).Scan(&items).Error
	if items == nil {
		items = []CommenterHighlight{}
	}
	return items, err
}

func (s *Service) sampleYearContent(
	ctx context.Context,
	start, end time.Time,
) ([]contentSample, []contentSample, []string, []commentSample, error) {
	var articles []contentSample
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			a.title,
			COALESCE(NULLIF(TRIM(a.ai_summary), ''), NULLIF(TRIM(a.summary), ''), LEFT(a.content, 160)) AS summary,
			EXTRACT(MONTH FROM a.created_at)::int AS month,
			COALESCE(am.views, 0) AS views
		FROM article a
		LEFT JOIN article_metrics am ON am.article_id = a.id
		WHERE a.deleted_at IS NULL AND a.is_published = true AND a.created_at >= ? AND a.created_at < ?
		ORDER BY COALESCE(am.views, 0) DESC, a.created_at DESC
		LIMIT 6
	`, start, end).Scan(&articles).Error; err != nil {
		return nil, nil, nil, nil, err
	}

	var moments []contentSample
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			m.title,
			COALESCE(NULLIF(TRIM(m.ai_summary), ''), NULLIF(TRIM(m.summary), ''), LEFT(m.content, 140)) AS summary,
			EXTRACT(MONTH FROM m.created_at)::int AS month,
			COALESCE(mm.views, 0) AS views
		FROM moment m
		LEFT JOIN moment_metrics mm ON mm.moment_id = m.id
		WHERE m.deleted_at IS NULL AND m.is_published = true AND m.created_at >= ? AND m.created_at < ?
		ORDER BY COALESCE(mm.views, 0) DESC, m.created_at DESC
		LIMIT 5
	`, start, end).Scan(&moments).Error; err != nil {
		return nil, nil, nil, nil, err
	}

	var thinkings []string
	if err := s.db.WithContext(ctx).Raw(`
		SELECT LEFT(content, 120) AS content
		FROM thinking
		WHERE created_at >= ? AND created_at < ?
		ORDER BY created_at DESC
		LIMIT 5
	`, start, end).Scan(&thinkings).Error; err != nil {
		return nil, nil, nil, nil, err
	}

	var comments []commentSample
	if err := s.db.WithContext(ctx).Raw(`
		SELECT nick_name, LEFT(content, 120) AS content
		FROM comment
		WHERE deleted_at IS NULL
			AND status = 'approved'
			AND is_owner = false
			AND TRIM(content) <> ''
			AND created_at >= ? AND created_at < ?
		ORDER BY CHAR_LENGTH(content) DESC, created_at DESC
		LIMIT 8
	`, start, end).Scan(&comments).Error; err != nil {
		return nil, nil, nil, nil, err
	}

	return articles, moments, thinkings, comments, nil
}

func (s *Service) getStoredAIReport(ctx context.Context, year int) (*StoredAIReport, error) {
	var rec model.AnnualReport
	err := s.db.WithContext(ctx).Where("year = ?", year).First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	var prefs AIPreferences
	_ = json.Unmarshal(rec.Preferences, &prefs)
	prefs = NormalizePreferences(prefs)

	var report AIReportResult
	if err := json.Unmarshal(rec.AIReport, &report); err != nil {
		return nil, nil
	}
	if strings.TrimSpace(report.Opening) == "" {
		return nil, nil
	}

	return &StoredAIReport{
		Year:           rec.Year,
		Preferences:    prefs,
		Report:         report,
		ModelID:        rec.ModelID,
		ProviderName:   rec.ProviderName,
		DataSnapshotAt: rec.DataSnapshotAt,
		UpdatedAt:      rec.UpdatedAt,
	}, nil
}

func (s *Service) saveStoredAIReport(ctx context.Context, stored *StoredAIReport) error {
	prefsJSON, err := json.Marshal(stored.Preferences)
	if err != nil {
		return err
	}
	reportJSON, err := json.Marshal(stored.Report)
	if err != nil {
		return err
	}

	rec := model.AnnualReport{
		Year:           stored.Year,
		Preferences:    prefsJSON,
		AIReport:       reportJSON,
		ModelID:        stored.ModelID,
		ProviderName:   stored.ProviderName,
		DataSnapshotAt: stored.DataSnapshotAt,
		UpdatedAt:      stored.UpdatedAt,
	}

	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "year"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"preferences",
			"ai_report",
			"model_id",
			"provider_name",
			"data_snapshot_at",
			"updated_at",
		}),
	}).Create(&rec).Error
}

// 确保 *appai.Service 满足 AIService 接口。
var _ AIService = (*appai.Service)(nil)
