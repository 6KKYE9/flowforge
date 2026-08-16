package graph

import (
	"fmt"
	"sync"
)

// Status 是单个任务跑完后的状态。
type Status struct {
	Name    string
	Err     error
	Skipped bool // 上游失败被连带取消
}

// Result 是整次执行的汇总。
type Result struct {
	mu     sync.Mutex
	status map[string]*Status
	order  []string
}

func newResult(names []string) *Result {
	r := &Result{status: make(map[string]*Status)}
	for _, n := range names {
		r.status[n] = &Status{Name: n}
	}
	return r
}

// StatusOf 取某任务结果。
func (r *Result) StatusOf(name string) (Status, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.status[name]
	if !ok {
		return Status{}, false
	}
	return *s, true
}

// Failed 返回失败的任务名列表（不含被跳过）。
func (r *Result) Failed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, n := range r.order {
		if s := r.status[n]; s.Err != nil {
			out = append(out, n)
		}
	}
	return out
}

// Run 按依赖并发执行整张图。
// workers 是最大并发数，<=0 时退化为任务总数。
func (g *Graph) Run(workers int) (*Result, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}
	order, _ := g.topoOrder()
	res := newResult(g.order)
	res.order = order
	ctx := newCtx()

	depCount := make(map[string]int) // 还剩几个依赖没完成
	for _, name := range g.order {
		depCount[name] = len(g.tasks[name].Depends)
	}

	// finish 是某任务结束时的通知，驱动下游解锁
	finish := make(chan string, len(g.tasks))
	// 取消传播：失败任务的下游直接标 skipped，不进执行
	skip := make(chan string, len(g.tasks))

	sem := make(chan struct{}, workers)
	if workers <= 0 || workers > len(g.tasks) {
		sem = make(chan struct{}, len(g.tasks))
	}
	if cap(sem) == 0 {
		sem = make(chan struct{}, 1)
	}

	start := func(name string) {
		if res.status[name].Skipped {
			finish <- name
			return
		}
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			err := g.tasks[name].Run(ctx)
			res.mu.Lock()
			res.status[name].Err = err
			res.mu.Unlock()
			if err != nil {
				skip <- name
			}
			finish <- name
		}()
	}

	// 初始启动所有无依赖任务
	for _, name := range order {
		if depCount[name] == 0 {
			start(name)
		}
	}

	remaining := len(g.tasks)
	for remaining > 0 {
		select {
		case name := <-skip:
			// 把 name 的所有下游标 skipped 并结束它们（递归）
			for _, m := range g.order {
				if contains(g.tasks[m].Depends, name) && !res.status[m].Skipped && res.status[m].Err == nil {
					res.mu.Lock()
					res.status[m].Skipped = true
					res.mu.Unlock()
					// 标 skipped 的任务自身也要走 finish，让它的下游继续
					finish <- m
					// 继续向下传播：m 的下游也 skipped
					skip <- m
				}
			}
		case name := <-finish:
			remaining--
			for _, m := range g.order {
				if contains(g.tasks[m].Depends, name) {
					depCount[m]--
					if depCount[m] == 0 && !res.status[m].Skipped {
						start(m)
					}
				}
			}
		}
	}
	ctx.cancel()
	return res, nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// String 把结果打印成可读的多行文本。
func (r *Result) String() string {
	out := ""
	for _, n := range r.order {
		s := r.status[n]
		switch {
		case s.Err != nil:
			out += fmt.Sprintf("FAIL %s: %v\n", n, s.Err)
		case s.Skipped:
			out += fmt.Sprintf("SKIP %s (依赖失败)\n", n)
		default:
			out += fmt.Sprintf("OK   %s\n", n)
		}
	}
	return out
}
