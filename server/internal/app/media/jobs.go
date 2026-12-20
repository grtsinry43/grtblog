package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	domainmedia "github.com/grtsinry43/grtblog-v2/server/internal/domain/media"
)

type MediaJobType string

const (
	MediaJobTypeCompressBatch   MediaJobType = "compress_batch"
	MediaJobTypeSync            MediaJobType = "sync"
	MediaJobTypeExtInfoBackfill MediaJobType = "ext_info_backfill"
)

type MediaJobStatus string

const (
	MediaJobStatusQueued    MediaJobStatus = "queued"
	MediaJobStatusRunning   MediaJobStatus = "running"
	MediaJobStatusCompleted MediaJobStatus = "completed"
	MediaJobStatusFailed    MediaJobStatus = "failed"
	MediaJobStatusCancelled MediaJobStatus = "cancelled"
)

const (
	mediaJobRetention      = 30 * time.Minute
	mediaJobActiveTTL      = 2 * time.Hour
	mediaJobMaxHistory     = 20
	mediaJobMaxLogLines    = 80
	mediaJobTimeout        = 2 * time.Hour
	mediaJobRedisOpTimeout = 3 * time.Second
)

type MediaJobLogEntry struct {
	Time    string `json:"time"`
	Action  string `json:"action"`
	Message string `json:"message"`
}

type CompressJobItem struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	PublicURL          string `json:"publicUrl"`
	ResultPublicURL    string `json:"resultPublicUrl,omitempty"`
	Status             string `json:"status"` // pending | running | done | skipped | error | cancelled
	OriginalSize       int64  `json:"originalSize"`
	CompressedSize     int64  `json:"compressedSize,omitempty"`
	SavedBytes         int64  `json:"savedBytes,omitempty"`
	OriginalWidth      int    `json:"originalWidth,omitempty"`
	OriginalHeight     int    `json:"originalHeight,omitempty"`
	CompressedWidth    int    `json:"compressedWidth,omitempty"`
	CompressedHeight   int    `json:"compressedHeight,omitempty"`
	Quality            int    `json:"quality,omitempty"`
	Lossless           bool   `json:"lossless,omitempty"`
	ReachedTarget      bool   `json:"reachedTarget,omitempty"`
	PathChanged        bool   `json:"pathChanged,omitempty"`
	ReplacedReferences int64  `json:"replacedReferences,omitempty"`
	Message            string `json:"message,omitempty"`
}

type CompressBatchSummary struct {
	Total                   int   `json:"total"`
	Done                    int   `json:"done"`
	Skipped                 int   `json:"skipped"`
	Failed                  int   `json:"failed"`
	Cancelled               int   `json:"cancelled"`
	TotalSavedBytes         int64 `json:"totalSavedBytes"`
	TotalReplacedReferences int64 `json:"totalReplacedReferences"`
}

type MediaJobSnapshot struct {
	ID               string                    `json:"id"`
	Type             MediaJobType              `json:"type"`
	Status           MediaJobStatus            `json:"status"`
	Phase            string                    `json:"phase"`
	PhaseTitle       string                    `json:"phaseTitle"`
	Current          int                       `json:"current"`
	Total            int                       `json:"total"`
	CurrentItem      string                    `json:"currentItem,omitempty"`
	ProcessingIDs    []int64                   `json:"processingIds,omitempty"`
	TargetSizeKB     int64                     `json:"targetSizeKb,omitempty"`
	ConvertToWebP    bool                      `json:"convertToWebp,omitempty"`
	Items            []CompressJobItem         `json:"items,omitempty"`
	Logs             []MediaJobLogEntry        `json:"logs"`
	IndexSummary     *SyncResult               `json:"indexSummary,omitempty"`
	ThumbnailSummary *BackfillThumbnailsResult `json:"thumbnailSummary,omitempty"`
	ExtInfoSummary   *ExtInfoBackfillSummary   `json:"extInfoSummary,omitempty"`
	CompressSummary  *CompressBatchSummary     `json:"compressSummary,omitempty"`
	Message          string                    `json:"message,omitempty"`
	Error            string                    `json:"error,omitempty"`
	CreatedAt        time.Time                 `json:"createdAt"`
	StartedAt        *time.Time                `json:"startedAt,omitempty"`
	FinishedAt       *time.Time                `json:"finishedAt,omitempty"`
}

type mediaJobStore interface {
	Save(ctx context.Context, snap MediaJobSnapshot, ttl time.Duration) error
	Get(ctx context.Context, id string) (*MediaJobSnapshot, bool, error)
	List(ctx context.Context, limit int) ([]MediaJobSnapshot, error)
}

type redisMediaJobStore struct {
	client *redis.Client
	prefix string
}

func newRedisMediaJobStore(client *redis.Client, prefix string) *redisMediaJobStore {
	return &redisMediaJobStore{
		client: client,
		prefix: prefix,
	}
}

func (s *redisMediaJobStore) itemKey(id string) string {
	return s.prefix + "media:jobs:item:" + id
}

func (s *redisMediaJobStore) indexKey() string {
	return s.prefix + "media:jobs:index"
}

func (s *redisMediaJobStore) Save(ctx context.Context, snap MediaJobSnapshot, ttl time.Duration) error {
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	if ttl <= 0 {
		ttl = mediaJobRetention
	}
	pipe := s.client.Pipeline()
	pipe.Set(ctx, s.itemKey(snap.ID), raw, ttl)
	pipe.ZAdd(ctx, s.indexKey(), redis.Z{
		Score:  float64(snap.CreatedAt.UnixMilli()),
		Member: snap.ID,
	})
	// 仅保留最新 mediaJobMaxHistory 条索引，超出部分自动裁掉
	pipe.ZRemRangeByRank(ctx, s.indexKey(), 0, -int64(mediaJobMaxHistory+1))
	pipe.Expire(ctx, s.indexKey(), mediaJobActiveTTL)
	_, err = pipe.Exec(ctx)
	return err
}

func (s *redisMediaJobStore) Get(ctx context.Context, id string) (*MediaJobSnapshot, bool, error) {
	raw, err := s.client.Get(ctx, s.itemKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var snap MediaJobSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, false, err
	}
	if snap.Logs == nil {
		snap.Logs = []MediaJobLogEntry{}
	}
	return &snap, true, nil
}

func (s *redisMediaJobStore) List(ctx context.Context, limit int) ([]MediaJobSnapshot, error) {
	if limit <= 0 {
		limit = mediaJobMaxHistory
	}
	ids, err := s.client.ZRevRange(ctx, s.indexKey(), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []MediaJobSnapshot{}, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = s.itemKey(id)
	}
	vals, err := s.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	res := make([]MediaJobSnapshot, 0, len(ids))
	var expiredIDs []any
	for i, v := range vals {
		if v == nil {
			expiredIDs = append(expiredIDs, ids[i])
			continue
		}
		var raw []byte
		switch tv := v.(type) {
		case string:
			raw = []byte(tv)
		case []byte:
			raw = tv
		default:
			continue
		}
		var snap MediaJobSnapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			continue
		}
		if snap.Logs == nil {
			snap.Logs = []MediaJobLogEntry{}
		}
		res = append(res, snap)
	}
	if len(expiredIDs) > 0 {
		_ = s.client.ZRem(ctx, s.indexKey(), expiredIDs...).Err()
	}
	return res, nil
}

type memoryJobItem struct {
	snap      MediaJobSnapshot
	expiresAt time.Time
}

type memoryMediaJobStore struct {
	mu    sync.Mutex
	items map[string]memoryJobItem
	order []string
}

func newMemoryMediaJobStore() *memoryMediaJobStore {
	return &memoryMediaJobStore{
		items: make(map[string]memoryJobItem),
	}
}

func (s *memoryMediaJobStore) Save(_ context.Context, snap MediaJobSnapshot, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if ttl <= 0 {
		ttl = mediaJobRetention
	}
	_, exists := s.items[snap.ID]
	s.items[snap.ID] = memoryJobItem{
		snap:      cloneJobSnapshot(snap),
		expiresAt: now.Add(ttl),
	}
	if !exists {
		s.order = append([]string{snap.ID}, s.order...)
	}
	s.pruneLocked(now)
	return nil
}

func (s *memoryMediaJobStore) Get(_ context.Context, id string) (*MediaJobSnapshot, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.pruneLocked(now)
	item, ok := s.items[id]
	if !ok {
		return nil, false, nil
	}
	cp := cloneJobSnapshot(item.snap)
	return &cp, true, nil
}

func (s *memoryMediaJobStore) List(_ context.Context, limit int) ([]MediaJobSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.pruneLocked(now)
	if limit <= 0 || limit > len(s.order) {
		limit = len(s.order)
	}
	res := make([]MediaJobSnapshot, 0, limit)
	for _, id := range s.order[:limit] {
		if item, ok := s.items[id]; ok {
			res = append(res, cloneJobSnapshot(item.snap))
		}
	}
	return res, nil
}

func (s *memoryMediaJobStore) pruneLocked(now time.Time) {
	kept := make([]string, 0, len(s.order))
	for _, id := range s.order {
		item, ok := s.items[id]
		if !ok {
			continue
		}
		if !isActiveJobStatus(item.snap.Status) {
			if now.After(item.expiresAt) || len(kept) >= mediaJobMaxHistory {
				delete(s.items, id)
				continue
			}
		}
		kept = append(kept, id)
	}
	s.order = kept
}

// MediaJobManager 串行管理资源管理页的所有重型后台任务；状态持久化在 Redis（无 Redis 时自动降级内存），单工作协程保护小 VPS 性能。
type MediaJobManager struct {
	service *Service
	store   mediaJobStore

	mu            sync.Mutex
	queue         []string                      // 本地待执行 FIFO 队列
	liveJobs      map[string]struct{}           // 当前进程中活跃（queued/running）的任务集合
	cancels       map[string]context.CancelFunc // 正在运行任务的取消句柄
	workerRunning bool
}

func newMediaJobManager(svc *Service) *MediaJobManager {
	var store mediaJobStore
	if svc != nil && svc.redisClient != nil {
		store = newRedisMediaJobStore(svc.redisClient, svc.redisPrefix)
	} else {
		store = newMemoryMediaJobStore()
	}
	return &MediaJobManager{
		service:  svc,
		store:    store,
		liveJobs: make(map[string]struct{}),
		cancels:  make(map[string]context.CancelFunc),
	}
}

func (s *Service) StartCompressBatchJob(ctx context.Context, ids []int64, targetSizeKB int64, convertToWebP bool) (*MediaJobSnapshot, error) {
	if targetSizeKB <= 0 {
		return nil, domainmedia.ErrInvalidTargetSize
	}
	if len(ids) == 0 {
		return nil, errors.New("请至少选择一张需要压缩的图片")
	}

	seen := make(map[int64]struct{}, len(ids))
	items := make([]CompressJobItem, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}

		file, err := s.repo.FindByID(ctx, id)
		if err != nil {
			items = append(items, CompressJobItem{
				ID:      id,
				Name:    fmt.Sprintf("#%d", id),
				Status:  "error",
				Message: "文件记录不存在",
			})
			continue
		}
		items = append(items, CompressJobItem{
			ID:           file.ID,
			Name:         file.Name,
			PublicURL:    "/uploads" + file.Path,
			OriginalSize: file.Size,
			Status:       "pending",
		})
	}
	if len(items) == 0 {
		return nil, errors.New("没有有效的待压缩图片")
	}

	now := time.Now()
	snap := MediaJobSnapshot{
		ID:            uuid.NewString(),
		Type:          MediaJobTypeCompressBatch,
		Status:        MediaJobStatusQueued,
		Phase:         "queued",
		PhaseTitle:    "等待后台执行队列...",
		Current:       0,
		Total:         len(items),
		TargetSizeKB:  targetSizeKB,
		ConvertToWebP: convertToWebP,
		Items:         items,
		Logs: []MediaJobLogEntry{
			{
				Time:    now.Format("15:04:05"),
				Action:  "queued",
				Message: fmt.Sprintf("已加入后台低负载压缩队列（共 %d 张，目标 ≤ %d KB）", len(items), targetSizeKB),
			},
		},
		Message:   "已提交后台压缩任务，正在排队等待执行",
		CreatedAt: now,
	}

	res := s.jobManager().enqueue(snap, false)
	return &res, nil
}

func (s *Service) StartSyncJob() *MediaJobSnapshot {
	now := time.Now()
	snap := MediaJobSnapshot{
		ID:         uuid.NewString(),
		Type:       MediaJobTypeSync,
		Status:     MediaJobStatusQueued,
		Phase:      "queued",
		PhaseTitle: "等待后台执行队列...",
		Logs: []MediaJobLogEntry{
			{
				Time:    now.Format("15:04:05"),
				Action:  "queued",
				Message: "已加入后台同步索引与补全缩略图队列",
			},
		},
		Message:   "已提交后台同步任务，正在排队等待执行",
		CreatedAt: now,
	}
	res := s.jobManager().enqueue(snap, true)
	return &res
}

func (s *Service) StartExtInfoBackfillJob() (*MediaJobSnapshot, error) {
	if s.extInfoStore == nil {
		return nil, errors.New("content ext_info store not configured")
	}
	now := time.Now()
	snap := MediaJobSnapshot{
		ID:         uuid.NewString(),
		Type:       MediaJobTypeExtInfoBackfill,
		Status:     MediaJobStatusQueued,
		Phase:      "queued",
		PhaseTitle: "等待后台执行队列...",
		Logs: []MediaJobLogEntry{
			{
				Time:    now.Format("15:04:05"),
				Action:  "queued",
				Message: "已加入后台历史图片优化信息补全队列",
			},
		},
		Message:   "已提交后台补全任务，正在排队等待执行",
		CreatedAt: now,
	}
	res := s.jobManager().enqueue(snap, true)
	return &res, nil
}

func (s *Service) ListJobs() []MediaJobSnapshot {
	return s.jobManager().list()
}

func (s *Service) GetJob(id string) (*MediaJobSnapshot, bool) {
	return s.jobManager().get(id)
}

func (s *Service) CancelJob(id string) (*MediaJobSnapshot, bool) {
	return s.jobManager().cancel(id)
}

func storeContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), mediaJobRedisOpTimeout)
}

func ttlForJob(status MediaJobStatus) time.Duration {
	if isActiveJobStatus(status) {
		return mediaJobActiveTTL
	}
	return mediaJobRetention
}

func (m *MediaJobManager) saveSnapshot(snap MediaJobSnapshot) {
	ctx, cancel := storeContext()
	defer cancel()
	_ = m.store.Save(ctx, snap, ttlForJob(snap.Status))
}

// reconcileOrphanedActiveJob 当后端重启后，Redis 中遗留的 queued/running 任务已无工作协程在跑，自动收口为失败以免前端无限轮询。
func (m *MediaJobManager) reconcileOrphanedActiveJob(snap *MediaJobSnapshot) {
	if snap == nil || !isActiveJobStatus(snap.Status) {
		return
	}
	m.mu.Lock()
	_, alive := m.liveJobs[snap.ID]
	m.mu.Unlock()
	if alive {
		return
	}

	now := time.Now()
	snap.Status = MediaJobStatusFailed
	snap.Phase = "error"
	snap.PhaseTitle = "任务因服务重启中断"
	snap.CurrentItem = ""
	snap.ProcessingIDs = nil
	snap.Error = "服务已重启，后台任务中断，请重新发起"
	snap.Message = snap.Error
	snap.FinishedAt = &now
	appendJobLogLocked(snap, "error", snap.Error)
	m.saveSnapshot(*snap)
}

func (m *MediaJobManager) enqueue(snap MediaJobSnapshot, dedupeActiveByType bool) MediaJobSnapshot {
	m.mu.Lock()
	if dedupeActiveByType {
		ctx, cancel := storeContext()
		existing, _ := m.store.List(ctx, mediaJobMaxHistory)
		cancel()
		for i := range existing {
			if existing[i].Type == snap.Type && isActiveJobStatus(existing[i].Status) {
				if _, alive := m.liveJobs[existing[i].ID]; alive {
					m.mu.Unlock()
					return cloneJobSnapshot(existing[i])
				}
			}
		}
	}

	m.liveJobs[snap.ID] = struct{}{}
	m.queue = append(m.queue, snap.ID)
	m.saveSnapshot(snap)

	if !m.workerRunning {
		m.workerRunning = true
		go m.runWorker()
	}
	m.mu.Unlock()

	return cloneJobSnapshot(snap)
}

func (m *MediaJobManager) list() []MediaJobSnapshot {
	ctx, cancel := storeContext()
	defer cancel()
	items, err := m.store.List(ctx, mediaJobMaxHistory)
	if err != nil {
		return []MediaJobSnapshot{}
	}
	for i := range items {
		m.reconcileOrphanedActiveJob(&items[i])
	}
	return items
}

func (m *MediaJobManager) get(id string) (*MediaJobSnapshot, bool) {
	ctx, cancel := storeContext()
	defer cancel()
	snap, ok, err := m.store.Get(ctx, strings.TrimSpace(id))
	if err != nil || !ok || snap == nil {
		return nil, false
	}
	m.reconcileOrphanedActiveJob(snap)
	return snap, true
}

func (m *MediaJobManager) cancel(id string) (*MediaJobSnapshot, bool) {
	trimmed := strings.TrimSpace(id)
	m.mu.Lock()
	ctx, cancelOp := storeContext()
	snap, ok, err := m.store.Get(ctx, trimmed)
	cancelOp()
	if err != nil || !ok || snap == nil {
		m.mu.Unlock()
		return nil, false
	}

	var cancelFn context.CancelFunc
	switch snap.Status {
	case MediaJobStatusQueued:
		now := time.Now()
		snap.Status = MediaJobStatusCancelled
		snap.Phase = "cancelled"
		snap.PhaseTitle = "任务已取消"
		snap.Message = "任务在排队阶段已取消"
		snap.FinishedAt = &now
		snap.ProcessingIDs = nil
		for i := range snap.Items {
			if snap.Items[i].Status == "pending" {
				snap.Items[i].Status = "cancelled"
				snap.Items[i].Message = "已取消"
			}
		}
		appendJobLogLocked(snap, "cancelled", "任务已取消")
		m.queue = slices.DeleteFunc(m.queue, func(qid string) bool { return qid == snap.ID })
		delete(m.liveJobs, snap.ID)
		m.saveSnapshot(*snap)
	case MediaJobStatusRunning:
		cancelFn = m.cancels[snap.ID]
		if cancelFn == nil {
			// 非本进程遗留任务，直接标记取消
			now := time.Now()
			snap.Status = MediaJobStatusCancelled
			snap.Phase = "cancelled"
			snap.PhaseTitle = "任务已取消"
			snap.Message = "任务已取消"
			snap.FinishedAt = &now
			snap.ProcessingIDs = nil
			delete(m.liveJobs, snap.ID)
		} else {
			snap.Message = "正在取消任务，当前步骤结束后停止..."
			appendJobLogLocked(snap, "cancelling", "已收到取消指令，正在安全停止...")
		}
		m.saveSnapshot(*snap)
	}
	cp := cloneJobSnapshot(*snap)
	m.mu.Unlock()

	if cancelFn != nil {
		cancelFn()
	}
	return &cp, true
}

func (m *MediaJobManager) runWorker() {
	for {
		m.mu.Lock()
		if len(m.queue) == 0 {
			m.workerRunning = false
			m.mu.Unlock()
			return
		}
		jobID := m.queue[0]
		m.queue = m.queue[1:]

		ctxRead, cancelRead := storeContext()
		snap, ok, err := m.store.Get(ctxRead, jobID)
		cancelRead()
		if err != nil || !ok || snap == nil || snap.Status != MediaJobStatusQueued {
			delete(m.liveJobs, jobID)
			m.mu.Unlock()
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), mediaJobTimeout)
		now := time.Now()
		m.cancels[jobID] = cancel
		snap.Status = MediaJobStatusRunning
		snap.StartedAt = &now
		snap.Phase = "running"
		snap.Message = "后台慢速执行中（已限流保护服务器负载）"
		jobType := snap.Type
		m.saveSnapshot(*snap)
		m.mu.Unlock()

		switch jobType {
		case MediaJobTypeCompressBatch:
			m.executeCompressBatch(ctx, jobID)
		case MediaJobTypeSync:
			m.executeSync(ctx, jobID)
		case MediaJobTypeExtInfoBackfill:
			m.executeExtInfoBackfill(ctx, jobID)
		}

		cancel()
		m.mu.Lock()
		delete(m.cancels, jobID)
		delete(m.liveJobs, jobID)
		m.mu.Unlock()
	}
}

func (m *MediaJobManager) executeCompressBatch(ctx context.Context, jobID string) {
	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Phase = "compressing"
		s.PhaseTitle = "正在后台逐张压缩图片（低负载模式）"
		appendJobLogLocked(s, "running", "开始逐张低负载压缩，图间自动休眠让出 CPU")
	})

	snap, ok := m.get(jobID)
	if !ok {
		return
	}
	total := len(snap.Items)
	summary := &CompressBatchSummary{Total: total}

	for idx, item := range snap.Items {
		if ctx.Err() != nil {
			break
		}
		if item.Status != "pending" {
			summary.Failed++
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Current = idx + 1
				s.CompressSummary = cloneCompressSummary(summary)
			})
			continue
		}

		m.update(jobID, func(s *MediaJobSnapshot) {
			s.Current = idx
			s.CurrentItem = item.Name
			s.ProcessingIDs = []int64{item.ID}
			if idx < len(s.Items) {
				s.Items[idx].Status = "running"
				s.Items[idx].Message = ""
			}
			appendJobLogLocked(s, "processing", fmt.Sprintf("开始处理 %s (%d/%d)", item.Name, idx+1, total))
		})

		started := time.Now()
		res, err := m.service.compressForBatch(ctx, item.ID, snap.TargetSizeKB, snap.ConvertToWebP)
		elapsed := time.Since(started)

		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				break
			}
			summary.Failed++
			errMsg := err.Error()
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Current = idx + 1
				s.ProcessingIDs = nil
				if idx < len(s.Items) {
					s.Items[idx].Status = "error"
					s.Items[idx].Message = errMsg
				}
				s.CompressSummary = cloneCompressSummary(summary)
				appendJobLogLocked(s, "failed", fmt.Sprintf("%s 失败: %s", item.Name, errMsg))
			})
		} else if res.Skipped {
			summary.Skipped++
			reason := res.SkipReason
			if reason == "" {
				reason = "压缩后体积未减小，已跳过"
			}
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Current = idx + 1
				s.ProcessingIDs = nil
				if idx < len(s.Items) {
					s.Items[idx].OriginalSize = res.OriginalSize
					s.Items[idx].CompressedSize = res.CompressedSize
					s.Items[idx].SavedBytes = 0
					s.Items[idx].OriginalWidth = res.OriginalWidth
					s.Items[idx].OriginalHeight = res.OriginalHeight
					s.Items[idx].CompressedWidth = res.CompressedWidth
					s.Items[idx].CompressedHeight = res.CompressedHeight
					s.Items[idx].Status = "skipped"
					s.Items[idx].Message = reason
				}
				s.CompressSummary = cloneCompressSummary(summary)
				appendJobLogLocked(s, "skipped", fmt.Sprintf("%s 已跳过: %s", item.Name, reason))
			})
		} else {
			summary.Done++
			if res.SavedBytes > 0 {
				summary.TotalSavedBytes += res.SavedBytes
			}
			summary.TotalReplacedReferences += res.ReplacedReferences
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Current = idx + 1
				s.ProcessingIDs = nil
				if idx < len(s.Items) {
					s.Items[idx].Name = res.File.Name
					s.Items[idx].ResultPublicURL = "/uploads" + res.File.Path
					s.Items[idx].OriginalSize = res.OriginalSize
					s.Items[idx].CompressedSize = res.CompressedSize
					s.Items[idx].SavedBytes = res.SavedBytes
					s.Items[idx].OriginalWidth = res.OriginalWidth
					s.Items[idx].OriginalHeight = res.OriginalHeight
					s.Items[idx].CompressedWidth = res.CompressedWidth
					s.Items[idx].CompressedHeight = res.CompressedHeight
					s.Items[idx].Quality = res.Quality
					s.Items[idx].Lossless = res.Lossless
					s.Items[idx].ReachedTarget = res.ReachedTarget
					s.Items[idx].PathChanged = res.PathChanged
					s.Items[idx].ReplacedReferences = res.ReplacedReferences
					s.Items[idx].Status = "done"
					s.Items[idx].Message = ""
				}
				s.CompressSummary = cloneCompressSummary(summary)
				appendJobLogLocked(s, "done", fmt.Sprintf("%s 完成（%s -> %s，耗时 %s）",
					item.Name, formatBytesBrief(res.OriginalSize), formatBytesBrief(res.CompressedSize), elapsed.Round(time.Millisecond)))
			})
		}

		// 最后一张不再额外冷却，其余每张之后主动释放内存并让出 CPU
		if idx < total-1 {
			if paceErr := m.service.paceAfterHeavyWork(ctx, elapsed, true); paceErr != nil {
				break
			}
		} else {
			_ = m.service.paceAfterHeavyWork(context.Background(), 0, true)
		}
	}

	now := time.Now()
	if ctx.Err() != nil {
		m.update(jobID, func(s *MediaJobSnapshot) {
			for i := range s.Items {
				if s.Items[i].Status == "pending" || s.Items[i].Status == "running" {
					s.Items[i].Status = "cancelled"
					s.Items[i].Message = "已取消"
					summary.Cancelled++
				}
			}
			s.Status = MediaJobStatusCancelled
			s.Phase = "cancelled"
			s.PhaseTitle = "压缩任务已取消"
			s.CurrentItem = ""
			s.ProcessingIDs = nil
			s.CompressSummary = cloneCompressSummary(summary)
			s.Message = fmt.Sprintf("已取消：完成 %d 张，跳过 %d 张，失败 %d 张，取消 %d 张",
				summary.Done, summary.Skipped, summary.Failed, summary.Cancelled)
			s.FinishedAt = &now
			appendJobLogLocked(s, "cancelled", s.Message)
		})
		return
	}

	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Status = MediaJobStatusCompleted
		s.Phase = "done"
		s.PhaseTitle = "批量压缩已完成"
		s.Current = total
		s.CurrentItem = ""
		s.ProcessingIDs = nil
		s.CompressSummary = cloneCompressSummary(summary)
		s.Message = fmt.Sprintf("压缩完成：成功 %d 张，跳过 %d 张，失败 %d 张",
			summary.Done, summary.Skipped, summary.Failed)
		s.FinishedAt = &now
		appendJobLogLocked(s, "done", s.Message)
	})
}

func (m *MediaJobManager) executeSync(ctx context.Context, jobID string) {
	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Phase = "index"
		s.PhaseTitle = "阶段 1/2 · 同步磁盘索引"
	})

	err := m.service.SyncAndOptimizeStream(ctx, func(ev SyncStreamEvent) error {
		m.update(jobID, func(s *MediaJobSnapshot) {
			if ev.Phase != "" {
				s.Phase = ev.Phase
			}
			switch ev.Phase {
			case "index":
				s.PhaseTitle = "阶段 1/2 · 同步磁盘索引"
			case "thumbnail":
				s.PhaseTitle = "阶段 2/2 · 补全缺失缩略图"
			case "done":
				s.PhaseTitle = "同步与缩略图补全完成"
			}
			if ev.Total > 0 {
				s.Total = ev.Total
				s.Current = ev.Current
			}
			if ev.Name != "" {
				s.CurrentItem = ev.Name
			} else if ev.Path != "" {
				s.CurrentItem = ev.Path
			}
			if ev.Phase == "thumbnail" && ev.Action == "processing" && ev.FileID > 0 {
				s.ProcessingIDs = []int64{ev.FileID}
			} else if ev.Phase == "thumbnail" && ev.Action != "processing" {
				s.ProcessingIDs = nil
			}
			if ev.Index != nil {
				cp := *ev.Index
				s.IndexSummary = &cp
			}
			if ev.Thumbnails != nil {
				cp := *ev.Thumbnails
				s.ThumbnailSummary = &cp
			}

			if ev.Action != "unchanged" && ev.Action != "skipped" {
				label := ev.Name
				if label == "" {
					label = ev.Path
				}
				msg := ev.Message
				if label != "" && msg != "" {
					msg = label + " · " + msg
				} else if label != "" {
					msg = label
				}
				if msg != "" {
					appendJobLogLocked(s, ev.Action, msg)
				}
			}
		})
		return nil
	})

	now := time.Now()
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Status = MediaJobStatusCancelled
				s.Phase = "cancelled"
				s.PhaseTitle = "同步任务已取消"
				s.CurrentItem = ""
				s.ProcessingIDs = nil
				s.Message = "同步任务已取消"
				s.FinishedAt = &now
				appendJobLogLocked(s, "cancelled", "同步任务已取消")
			})
			return
		}
		m.update(jobID, func(s *MediaJobSnapshot) {
			s.Status = MediaJobStatusFailed
			s.Phase = "error"
			s.PhaseTitle = "同步失败"
			s.CurrentItem = ""
			s.ProcessingIDs = nil
			s.Error = err.Error()
			s.Message = err.Error()
			s.FinishedAt = &now
			appendJobLogLocked(s, "error", err.Error())
		})
		return
	}

	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Status = MediaJobStatusCompleted
		s.Phase = "done"
		s.PhaseTitle = "同步与缩略图补全完成"
		s.CurrentItem = ""
		s.ProcessingIDs = nil
		s.Message = "索引同步与缩略图补全已完成"
		s.FinishedAt = &now
	})
}

func (m *MediaJobManager) executeExtInfoBackfill(ctx context.Context, jobID string) {
	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Phase = "scanning"
		s.PhaseTitle = "正在加载文章、手记与页面列表..."
	})

	err := m.service.BackfillContentExtInfoStream(ctx, func(ev ExtInfoBackfillEvent) error {
		m.update(jobID, func(s *MediaJobSnapshot) {
			if ev.Phase != "" {
				s.Phase = ev.Phase
			}
			switch ev.Phase {
			case "scanning":
				s.PhaseTitle = "正在加载历史文章、手记与页面..."
			case "processing":
				s.PhaseTitle = "正在后台补全图片优化信息"
			case "done":
				s.PhaseTitle = "历史图片优化信息补全完成"
			}
			if ev.Total > 0 {
				s.Total = ev.Total
				s.Current = ev.Current
			}
			if ev.Title != "" {
				s.CurrentItem = fmt.Sprintf("[%s] %s", contentKindLabel(ev.Kind), ev.Title)
			}
			if ev.Summary != nil {
				cp := *ev.Summary
				s.ExtInfoSummary = &cp
			}
			if ev.Action != "skipped" {
				msg := ev.Message
				if ev.Title != "" && msg != "" {
					msg = fmt.Sprintf("[%s] %s · %s", contentKindLabel(ev.Kind), ev.Title, msg)
				}
				if msg != "" {
					appendJobLogLocked(s, ev.Action, msg)
				}
			}
		})
		return nil
	})

	now := time.Now()
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			m.update(jobID, func(s *MediaJobSnapshot) {
				s.Status = MediaJobStatusCancelled
				s.Phase = "cancelled"
				s.PhaseTitle = "补全任务已取消"
				s.CurrentItem = ""
				s.Message = "历史图片优化信息补全已取消"
				s.FinishedAt = &now
				appendJobLogLocked(s, "cancelled", "补全任务已取消")
			})
			return
		}
		m.update(jobID, func(s *MediaJobSnapshot) {
			s.Status = MediaJobStatusFailed
			s.Phase = "error"
			s.PhaseTitle = "补全失败"
			s.CurrentItem = ""
			s.Error = err.Error()
			s.Message = err.Error()
			s.FinishedAt = &now
			appendJobLogLocked(s, "error", err.Error())
		})
		return
	}

	m.update(jobID, func(s *MediaJobSnapshot) {
		s.Status = MediaJobStatusCompleted
		s.Phase = "done"
		s.PhaseTitle = "历史图片优化信息补全完成"
		s.CurrentItem = ""
		s.Message = "历史内容图片优化信息补全完成"
		s.FinishedAt = &now
	})
}

func (m *MediaJobManager) update(jobID string, fn func(*MediaJobSnapshot)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx, cancel := storeContext()
	snap, ok, err := m.store.Get(ctx, jobID)
	cancel()
	if err != nil || !ok || snap == nil {
		return
	}
	fn(snap)
	m.saveSnapshot(*snap)
}

func isActiveJobStatus(status MediaJobStatus) bool {
	return status == MediaJobStatusQueued || status == MediaJobStatusRunning
}

func appendJobLogLocked(s *MediaJobSnapshot, action, message string) {
	if strings.TrimSpace(message) == "" {
		return
	}
	s.Logs = append(s.Logs, MediaJobLogEntry{
		Time:    time.Now().Format("15:04:05"),
		Action:  action,
		Message: message,
	})
	if len(s.Logs) > mediaJobMaxLogLines {
		s.Logs = append([]MediaJobLogEntry(nil), s.Logs[len(s.Logs)-mediaJobMaxLogLines:]...)
	}
}

func cloneJobSnapshot(in MediaJobSnapshot) MediaJobSnapshot {
	out := in
	if len(in.ProcessingIDs) > 0 {
		out.ProcessingIDs = append([]int64(nil), in.ProcessingIDs...)
	}
	if len(in.Items) > 0 {
		out.Items = append([]CompressJobItem(nil), in.Items...)
	}
	if len(in.Logs) > 0 {
		out.Logs = append([]MediaJobLogEntry(nil), in.Logs...)
	} else {
		out.Logs = []MediaJobLogEntry{}
	}
	if in.IndexSummary != nil {
		cp := *in.IndexSummary
		out.IndexSummary = &cp
	}
	if in.ThumbnailSummary != nil {
		cp := *in.ThumbnailSummary
		out.ThumbnailSummary = &cp
	}
	if in.ExtInfoSummary != nil {
		cp := *in.ExtInfoSummary
		out.ExtInfoSummary = &cp
	}
	if in.CompressSummary != nil {
		cp := *in.CompressSummary
		out.CompressSummary = &cp
	}
	if in.StartedAt != nil {
		t := *in.StartedAt
		out.StartedAt = &t
	}
	if in.FinishedAt != nil {
		t := *in.FinishedAt
		out.FinishedAt = &t
	}
	return out
}

func cloneCompressSummary(in *CompressBatchSummary) *CompressBatchSummary {
	if in == nil {
		return nil
	}
	cp := *in
	return &cp
}

func contentKindLabel(kind string) string {
	switch kind {
	case "article":
		return "文章"
	case "moment":
		return "手记"
	case "page":
		return "页面"
	default:
		return kind
	}
}

func formatBytesBrief(n int64) string {
	if n >= 1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	}
	if n >= 1024 {
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%d B", n)
}
