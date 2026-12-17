package ai

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestAsyncJobHub_DetachedCompletionAndReuse(t *testing.T) {
	hub := NewAsyncJobHub[string]()
	started := make(chan struct{})
	release := make(chan struct{})
	var runs atomic.Int32

	_, ch1, unsub1 := hub.StartOrAttach("annual:2026", 5*time.Second, func(ctx context.Context, r *JobReporter[string]) (string, error) {
		runs.Add(1)
		r.SetStage("collecting", "整理数据中")
		r.SetPartial("2026 年的博客")
		close(started)
		<-release
		return "done-2026", nil
	})

	<-started

	// 同 key 并发请求应复用同一个后台任务，不重复执行
	snap2, ch2, unsub2 := hub.StartOrAttach("annual:2026", 5*time.Second, func(ctx context.Context, r *JobReporter[string]) (string, error) {
		runs.Add(1)
		return "should-not-run", nil
	})
	defer unsub2()

	if snap2.Status != JobStatusRunning {
		t.Fatalf("expected running snapshot, got %q", snap2.Status)
	}
	if snap2.Partial != "2026 年的博客" {
		t.Fatalf("expected partial replay, got %q", snap2.Partial)
	}

	// 模拟第一个前端 SSE 断开：取消订阅绝不能打断后台任务
	unsub1()
	for range ch1 {
	}

	close(release)

	var gotResult string
	for ev := range ch2 {
		if ev.Type == "result" {
			gotResult = ev.Data
		}
	}

	if gotResult != "done-2026" {
		t.Fatalf("expected result done-2026, got %q", gotResult)
	}
	if runs.Load() != 1 {
		t.Fatalf("expected worker to run exactly once, got %d", runs.Load())
	}
	if st := hub.GetStatus("annual:2026"); st.Status != JobStatusCompleted {
		t.Fatalf("expected completed status, got %q", st.Status)
	}

	// 完成后再次 Attach 应立刻拿到终态结果
	ok, _, ch3, unsub3 := hub.Attach("annual:2026")
	defer unsub3()
	if !ok {
		t.Fatalf("expected attach to find completed job")
	}
	ev, received := <-ch3
	if !received || ev.Type != "result" || ev.Data != "done-2026" {
		t.Fatalf("expected terminal result event, got %+v (received=%v)", ev, received)
	}
}
