package monitor

import (
	"context"
	"testing"
)

func TestSnapshot(t *testing.T) {
	r := NewRuntime(Options{MemoryLimitMiB: 1024})
	s := r.Snapshot()
	if s.Goroutines == 0 {
		t.Fatal("Goroutines 应至少为 1")
	}
	if s.TotalAlloc == 0 {
		t.Fatal("TotalAlloc 应为正数")
	}
}

func TestThresholds(t *testing.T) {
	r := NewRuntime(Options{MemoryLimitMiB: 100})
	limit := r.memoryLimit

	if !r.exceedsError(limit*9/10 + 1) {
		t.Fatal("超过 90% 应触发错误阈值")
	}
	if r.exceedsError(limit * 9 / 10) {
		t.Fatal("恰好 90% 不应触发错误阈值")
	}
	if !r.exceedsWarn(limit*8/10 + 1) {
		t.Fatal("超过 80% 应触发告警阈值")
	}
	if r.exceedsWarn(limit * 8 / 10) {
		t.Fatal("恰好 80% 不应触发告警阈值")
	}
}

func TestCheckNoExit(t *testing.T) {
	// 上限极大，进程内存远未超限，Check 不应返回 true。
	r := NewRuntime(Options{MemoryLimitMiB: 1 << 30})
	if r.Check(context.Background()) {
		t.Fatal("内存未超限时 Check 不应返回 true")
	}
}
