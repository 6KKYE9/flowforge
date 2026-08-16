package graph

import (
	"errors"
	"fmt"
)

// Task 是 DAG 里的一个节点。Depends 里写它依赖的任务名，
// 调度器会保证这些任务都跑完（且成功）后才轮到它。
type Task struct {
	Name    string
	Depends []string
	// Run 是真正的活。ctx 已携带取消信号，长跑任务应当 periodic 检查。
	Run func(ctx Ctx) error
}

// Ctx 传给每个任务，携带取消信号和共享的键值存储。
type Ctx interface {
	// Done 在流程被取消时关闭。
	Done() <-chan struct{}
	// Value / SetValue 在任务间共享数据，比如上游产出给下游消费。
	Value(key string) (any, bool)
	SetValue(key string, v any)
}

// Graph 是一组任务的依赖关系。
type Graph struct {
	tasks map[string]*Task
	order []string
}

// New 建一个空图。
func New() *Graph {
	return &Graph{tasks: make(map[string]*Task)}
}

// Add 注册一个任务，重名会报错。
func (g *Graph) Add(t *Task) error {
	if t == nil {
		return errors.New("task 是 nil")
	}
	if t.Name == "" {
		return errors.New("task 必须有名字")
	}
	if _, ok := g.tasks[t.Name]; ok {
		return fmt.Errorf("任务 %q 重复注册", t.Name)
	}
	g.tasks[t.Name] = t
	g.order = append(g.order, t.Name)
	return nil
}

// Task 取一个已注册的任务。
func (g *Graph) Task(name string) (*Task, bool) {
	t, ok := g.tasks[name]
	return t, ok
}

// Names 返回所有任务名（注册顺序）。
func (g *Graph) Names() []string {
	out := make([]string, len(g.order))
	copy(out, g.order)
	return out
}

// Validate 检查依赖是否都注册了、有没有环。
func (g *Graph) Validate() error {
	for _, name := range g.order {
		for _, d := range g.tasks[name].Depends {
			if _, ok := g.tasks[d]; !ok {
				return fmt.Errorf("任务 %q 依赖了不存在的 %q", name, d)
			}
		}
	}
	if _, err := g.topoOrder(); err != nil {
		return err
	}
	return nil
}

type cycleError struct{ path []string }

func (e *cycleError) Error() string {
	return "检测到环: " + join(e.path)
}

func join(names []string) string {
	out := ""
	for i, n := range names {
		if i > 0 {
			out += " -> "
		}
		out += n
	}
	return out
}

// topoOrder 做 Kahn 拓扑排序，返回执行顺序（被依赖的在前）。
func (g *Graph) topoOrder() ([]string, error) {
	indeg := make(map[string]int)
	adj := make(map[string][]string) // 依赖 -> 哪些任务依赖它
	for _, name := range g.order {
		indeg[name] = 0
	}
	for _, name := range g.order {
		for _, d := range g.tasks[name].Depends {
			indeg[name]++
			adj[d] = append(adj[d], name)
		}
	}
	// 入度为 0 的进队列，保持注册顺序让结果稳定。
	var queue []string
	for _, name := range g.order {
		if indeg[name] == 0 {
			queue = append(queue, name)
		}
	}
	var out []string
	visited := make(map[string]bool)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if visited[n] {
			continue
		}
		visited[n] = true
		out = append(out, n)
		for _, m := range adj[n] {
			indeg[m]--
			if indeg[m] == 0 {
				queue = append(queue, m)
			}
		}
	}
	if len(out) != len(g.tasks) {
		// 没排完说明有环，回溯出一条环路径方便报错。
		var inCycle []string
		for _, name := range g.order {
			if !visited[name] {
				inCycle = append(inCycle, name)
				break
			}
		}
		return nil, &cycleError{path: inCycle}
	}
	return out, nil
}
