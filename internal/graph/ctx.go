package graph

import "sync"

// memCtx 是 Ctx 的默认实现，用 map 存共享数据，带锁因为任务是并发跑的。
type memCtx struct {
	mu    sync.Mutex
	store map[string]any
	done  chan struct{}
}

func newCtx() *memCtx {
	return &memCtx{
		store: make(map[string]any),
		done:  make(chan struct{}),
	}
}

func (c *memCtx) Done() <-chan struct{} { return c.done }

func (c *memCtx) Value(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.store[key]
	return v, ok
}

func (c *memCtx) SetValue(key string, v any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = v
}

func (c *memCtx) cancel() {
	close(c.done)
}
