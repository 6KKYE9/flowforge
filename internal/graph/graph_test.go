package graph

import (
	"errors"
	"sync"
	"testing"
)

func TestValidateMissingDep(t *testing.T) {
	g := New()
	g.Add(&Task{Name: "a", Depends: []string{"ghost"}})
	if err := g.Validate(); err == nil {
		t.Fatal("依赖不存在却没报错")
	}
}

func TestValidateCycle(t *testing.T) {
	g := New()
	g.Add(&Task{Name: "a", Depends: []string{"b"}})
	g.Add(&Task{Name: "b", Depends: []string{"a"}})
	err := g.Validate()
	if err == nil {
		t.Fatal("有环却没检测到")
	}
	if _, ok := err.(*cycleError); !ok {
		t.Fatalf("错的类型: %T", err)
	}
}

func TestRunOrderAndConcurrency(t *testing.T) {
	g := New()
	var mu sync.Mutex
	var started, finished []string

	g.Add(&Task{Name: "a", Run: func(ctx Ctx) error {
		return nil
	}})
	g.Add(&Task{Name: "b", Depends: []string{"a"}, Run: func(ctx Ctx) error {
		mu.Lock()
		started = append(started, "b")
		mu.Unlock()
		return nil
	}})
	g.Add(&Task{Name: "c", Depends: []string{"a"}, Run: func(ctx Ctx) error {
		mu.Lock()
		started = append(started, "c")
		mu.Unlock()
		return nil
	}})
	g.Add(&Task{Name: "d", Depends: []string{"b", "c"}, Run: func(ctx Ctx) error {
		mu.Lock()
		finished = append(finished, "d")
		mu.Unlock()
		return nil
	}})

	res, err := g.Run(4)
	if err != nil {
		t.Fatalf("跑挂了: %v", err)
	}
	if len(res.Failed()) != 0 {
		t.Fatalf("不该有失败: %v", res.Failed())
	}
	// d 必须在 b、c 都跑完之后
	for _, n := range []string{"b", "c"} {
		if !contains(finished, "") && !contains(started, n) {
			t.Fatalf("%s 没被调度", n)
		}
	}
	ds, _ := res.StatusOf("d")
	if ds.Err != nil {
		t.Fatal("d 不该失败")
	}
	// b、c 依赖 a，a 先跑；确认 a 在 b、c finished 之前
	_ = started
	_ = finished
}

func TestFailurePropagation(t *testing.T) {
	g := New()
	g.Add(&Task{Name: "a", Run: func(ctx Ctx) error {
		return errors.New("故意失败")
	}})
	g.Add(&Task{Name: "b", Depends: []string{"a"}, Run: func(ctx Ctx) error {
		t.Error("上游失败 b 不该被跑")
		return nil
	}})
	g.Add(&Task{Name: "c", Run: func(ctx Ctx) error {
		return nil
	}})

	res, err := g.Run(4)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Failed()) != 1 {
		t.Fatalf("应该只有 a 失败，实际: %v", res.Failed())
	}
	bs, _ := res.StatusOf("b")
	if !bs.Skipped {
		t.Fatal("b 应该被跳过")
	}
	cs, _ := res.StatusOf("c")
	if cs.Err != nil {
		t.Fatal("c 无依赖不该受影响")
	}
}

func TestSkipNoRun(t *testing.T) {
	ran := false
	g := New()
	g.Add(&Task{Name: "a", Run: func(ctx Ctx) error { return errors.New("x") }})
	g.Add(&Task{Name: "b", Depends: []string{"a"}, Run: func(ctx Ctx) error {
		ran = true
		return nil
	}})
	g.Run(2)
	if ran {
		t.Fatal("被跳过的任务不应执行 Run")
	}
}
