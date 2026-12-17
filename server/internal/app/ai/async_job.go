package ai

import (
	"context"
	"sync"
	"time"
)

const (
	JobStatusIdle      = "idle"
	JobStatusRunning   = "running"
	JobStatusCompleted = "completed"
	JobStatusFailed    = "failed"
)

// JobEvent 表示后台异步 AI 任务向 SSE 订阅者推送的单条事件。
type JobEvent[T any] struct {
	Type    string `json:"type"` // "stage" | "partial" | "result" | "error"
	Stage   string `json:"stage,omitempty"`
	Message string `json:"message,omitempty"`
	Text    string `json:"text,omitempty"`
	Data    T      `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JobStatus 表示后台任务的对外可序列化运行快照。
type JobStatus struct {
	Status  string `json:"status"` // "idle" | "running" | "completed" | "failed"
	Stage   string `json:"stage,omitempty"`
	Message string `json:"message,omitempty"`
	Partial string `json:"partial,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JobReporter 供后台 worker 上报阶段与流式增量文本。
type JobReporter[T any] struct {
	hub *AsyncJobHub[T]
	job *asyncJob[T]
}

func (r *JobReporter[T]) SetStage(stage, message string) {
	r.hub.updateStage(r.job, stage, message)
}

func (r *JobReporter[T]) SetPartial(text string) {
	r.hub.updatePartial(r.job, text)
}

type asyncJob[T any] struct {
	status      string
	stage       string
	message     string
	partial     string
	result      T
	hasResult   bool
	errMsg      string
	finishedAt  time.Time
	nextSubID   int64
	subscribers map[int64]chan JobEvent[T]
}

// AsyncJobHub 按 key 管理与 HTTP 连接完全解耦的后台异步任务，
// 前端 SSE 仅作为只读进度订阅者，断开连接绝不会取消后台任务。
type AsyncJobHub[T any] struct {
	mu   sync.Mutex
	jobs map[string]*asyncJob[T]
}

func NewAsyncJobHub[T any]() *AsyncJobHub[T] {
	return &AsyncJobHub[T]{
		jobs: make(map[string]*asyncJob[T]),
	}
}

// GetStatus 返回指定 key 的当前任务状态（不存在或已过期时返回 idle）。
func (h *AsyncJobHub[T]) GetStatus(key string) JobStatus {
	h.mu.Lock()
	defer h.mu.Unlock()
	job, ok := h.jobs[key]
	if !ok {
		return JobStatus{Status: JobStatusIdle}
	}
	return snapshotOf(job)
}

// StartOrAttach 启动后台任务；若同 key 已有运行中任务，则直接复用并订阅其进度。
func (h *AsyncJobHub[T]) StartOrAttach(
	key string,
	timeout time.Duration,
	run func(ctx context.Context, reporter *JobReporter[T]) (T, error),
) (JobStatus, <-chan JobEvent[T], func()) {
	h.mu.Lock()
	existing, ok := h.jobs[key]
	if ok && existing.status == JobStatusRunning {
		subID, ch := addSubscriberLocked(existing)
		snap := snapshotOf(existing)
		h.mu.Unlock()
		return snap, ch, func() { h.removeSubscriber(existing, subID) }
	}

	job := &asyncJob[T]{
		status:      JobStatusRunning,
		subscribers: make(map[int64]chan JobEvent[T]),
	}
	h.jobs[key] = job
	subID, ch := addSubscriberLocked(job)
	snap := snapshotOf(job)
	h.mu.Unlock()

	reporter := &JobReporter[T]{hub: h, job: job}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		res, err := run(ctx, reporter)
		h.finish(job, res, err)
	}()

	return snap, ch, func() { h.removeSubscriber(job, subID) }
}

// Attach 挂载到已存在的任务（用于页面刷新/重进后继续观察进度）。
func (h *AsyncJobHub[T]) Attach(key string) (bool, JobStatus, <-chan JobEvent[T], func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	job, ok := h.jobs[key]
	if !ok {
		return false, JobStatus{Status: JobStatusIdle}, nil, func() {}
	}

	snap := snapshotOf(job)
	if job.status == JobStatusRunning {
		subID, ch := addSubscriberLocked(job)
		return true, snap, ch, func() { h.removeSubscriber(job, subID) }
	}

	ch := make(chan JobEvent[T], 1)
	if job.status == JobStatusCompleted && job.hasResult {
		ch <- JobEvent[T]{Type: "result", Data: job.result}
	} else if job.status == JobStatusFailed {
		ch <- JobEvent[T]{Type: "error", Error: job.errMsg}
	}
	close(ch)
	return true, snap, ch, func() {}
}

func (h *AsyncJobHub[T]) updateStage(job *asyncJob[T], stage, message string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if job.status != JobStatusRunning {
		return
	}
	job.stage = stage
	job.message = message
	broadcastLocked(job, JobEvent[T]{
		Type:    "stage",
		Stage:   stage,
		Message: message,
	})
}

func (h *AsyncJobHub[T]) updatePartial(job *asyncJob[T], text string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if job.status != JobStatusRunning {
		return
	}
	job.partial = text
	broadcastLocked(job, JobEvent[T]{
		Type: "partial",
		Text: text,
	})
}

func (h *AsyncJobHub[T]) finish(job *asyncJob[T], res T, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	job.finishedAt = time.Now()
	var terminal JobEvent[T]
	if err != nil {
		job.status = JobStatusFailed
		job.errMsg = err.Error()
		terminal = JobEvent[T]{Type: "error", Error: err.Error()}
	} else {
		job.status = JobStatusCompleted
		job.result = res
		job.hasResult = true
		terminal = JobEvent[T]{Type: "result", Data: res}
	}

	for id, ch := range job.subscribers {
		sendTerminal(ch, terminal)
		close(ch)
		delete(job.subscribers, id)
	}
}

func (h *AsyncJobHub[T]) removeSubscriber(job *asyncJob[T], subID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := job.subscribers[subID]; ok {
		delete(job.subscribers, subID)
		close(ch)
	}
}

func addSubscriberLocked[T any](job *asyncJob[T]) (int64, chan JobEvent[T]) {
	job.nextSubID++
	id := job.nextSubID
	ch := make(chan JobEvent[T], 64)
	job.subscribers[id] = ch
	return id, ch
}

func broadcastLocked[T any](job *asyncJob[T], ev JobEvent[T]) {
	for _, ch := range job.subscribers {
		select {
		case ch <- ev:
		default:
			// 慢消费者丢弃中间态，绝不阻塞后台任务
		}
	}
}

func sendTerminal[T any](ch chan JobEvent[T], ev JobEvent[T]) {
	select {
	case ch <- ev:
	default:
		// 腾出一个缓冲位确保终态事件必达
		select {
		case <-ch:
		default:
		}
		select {
		case ch <- ev:
		default:
		}
	}
}

func snapshotOf[T any](job *asyncJob[T]) JobStatus {
	return JobStatus{
		Status:  job.status,
		Stage:   job.stage,
		Message: job.message,
		Partial: job.partial,
		Error:   job.errMsg,
	}
}
