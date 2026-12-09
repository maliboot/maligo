// Package monitor 提供 OS 运行时监控，从 mago 的 autoloadx/osruntime.go 移植。
//
// 去掉对 mago config/copool/helper/gocron/hlog 的依赖：进程内存使用标准库
// runtime/metrics 读取，系统可用内存使用 gopsutil，日志使用 log/slog，
// 调度改为自带的 ticker 循环（替代 gocron）。
package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
)

// Options 监控配置。
type Options struct {
	// MemoryLimitMiB 进程内存上限（MiB）。0 表示取系统当前可用内存。
	MemoryLimitMiB uint64
	// Interval 检查间隔；<= 0 时默认 1 分钟。
	Interval time.Duration
	// Logger 日志输出；nil 用 slog.Default()。
	Logger *slog.Logger
	// Cleanup 内存超限（90%）时的清理回调，随后发送 SIGTERM 退出。
	Cleanup func(ctx context.Context)
}

// Runtime OS 运行时监控器。
type Runtime struct {
	opts        Options
	memoryLimit uint64
	memSamples  []metrics.Sample
	logger      *slog.Logger
}

// NewRuntime 构造监控器。
func NewRuntime(opts Options) *Runtime {
	ins := &Runtime{
		opts:        opts,
		memoryLimit: opts.MemoryLimitMiB * 1024 * 1024,
		logger:      opts.Logger,
	}
	if ins.logger == nil {
		ins.logger = slog.Default()
	}
	if ins.memoryLimit == 0 {
		vm, err := mem.VirtualMemory()
		if err != nil {
			ins.logger.Error("自动计算系统内存失败", "err", err)
			ins.memoryLimit = 1 << 30 // 兜底 1GiB
		} else {
			ins.memoryLimit = vm.Available
		}
	}
	ins.memSamples = []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/memory/classes/heap/stacks:bytes"},
		{Name: "/memory/classes/heap/unused:bytes"},
		{Name: "/memory/classes/heap/free:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
		{Name: "/memory/classes/os-stacks:bytes"},
		{Name: "/memory/classes/total:bytes"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	return ins
}

// Stats 一次监控采集到的进程内存指标（字节）。
type Stats struct {
	Goroutines uint64
	HeapAlloc  uint64
	Stacks     uint64
	HeapInuse  uint64
	HeapIdle   uint64
	TotalAlloc uint64 // 近似 Sys
	NumGC      uint64
}

// Snapshot 采集一次进程内存指标。
func (r *Runtime) Snapshot() Stats {
	metrics.Read(r.memSamples)
	heap := r.memSamples[0].Value.Uint64()
	stacks := r.memSamples[1].Value.Uint64() + r.memSamples[5].Value.Uint64()
	heapUnused := r.memSamples[2].Value.Uint64()
	heapIdle := r.memSamples[3].Value.Uint64() + r.memSamples[4].Value.Uint64() + heapUnused
	total := r.memSamples[6].Value.Uint64()
	numGC := r.memSamples[7].Value.Uint64()

	return Stats{
		Goroutines: uint64(runtime.NumGoroutine()),
		HeapAlloc:  heap,
		Stacks:     stacks,
		HeapInuse:  heap + stacks,
		HeapIdle:   heapIdle,
		TotalAlloc: total,
		NumGC:      numGC,
	}
}

// exceedsError 判断是否超过 90% 错误阈值。
func (r *Runtime) exceedsError(memBytes uint64) bool {
	return memBytes > r.memoryLimit*9/10
}

// exceedsWarn 判断是否超过 80% 告警阈值。
func (r *Runtime) exceedsWarn(memBytes uint64) bool {
	return memBytes > r.memoryLimit*8/10
}

// Check 执行一次监控：记录日志，超 80% 触发 GC，超 90% 调用 Cleanup 并返回
// true（表示应退出进程）。不直接退出进程，方便测试与由 Start 统一处理。
func (r *Runtime) Check(ctx context.Context) bool {
	s := r.Snapshot()
	r.log(s)

	switch {
	case r.exceedsError(s.TotalAlloc):
		if r.opts.Cleanup != nil {
			r.opts.Cleanup(ctx)
		}
		return true
	case r.exceedsWarn(s.TotalAlloc):
		r.logger.Warn("触发 GC 以缓解内存压力")
		runtime.GC()
	}
	return false
}

// Start 启动监控循环，每 Interval 检查一次；超限退出或 ctx 取消时返回。
func (r *Runtime) Start(ctx context.Context) error {
	interval := r.opts.Interval
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if r.Check(ctx) {
				return r.exit(ctx)
			}
		}
	}
}

func (r *Runtime) log(s Stats) {
	baseMsg := fmt.Sprintf(
		"Monitor CoNum: %d; TotalAlloc: %.2fMB(Threshold: %.2fMB)",
		s.Goroutines, bytesToMB(s.TotalAlloc), bytesToMB(r.memoryLimit),
	)
	memMsg := fmt.Sprintf(
		"Monitor MemStats: HeapAlloc=%.2fMB StacksAlloc=%.2fMB TotalAlloc=%.2fMB HeapInuse=%.2fMB HeapIdle=%.2fMB NumGC=%d",
		bytesToMB(s.HeapAlloc), bytesToMB(s.Stacks), bytesToMB(s.TotalAlloc),
		bytesToMB(s.HeapInuse), bytesToMB(s.HeapIdle), s.NumGC,
	)
	switch {
	case r.exceedsError(s.TotalAlloc):
		r.logger.Error(baseMsg)
		r.logger.Error(memMsg)
		r.logger.Error("内存超限", "stack", string(debug.Stack()))
	case r.exceedsWarn(s.TotalAlloc):
		r.logger.Warn(baseMsg)
		r.logger.Warn(memMsg)
	default:
		now := time.Now()
		if now.Minute() == 0 && now.Second() < 60 {
			r.logger.Info(baseMsg)
			r.logger.Info(memMsg)
		}
	}
}

func (r *Runtime) exit(_ context.Context) error {
	time.Sleep(time.Second * 5)
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		r.logger.Error("OSRuntime Failed to send SIGTERM", "err", err)
		os.Exit(500)
	}
	r.logger.Error("main.服务退出")
	return nil
}

func bytesToMB(b uint64) float64 {
	return float64(b) / 1024 / 1024
}
