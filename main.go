package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/kkye69/flowforge/internal/actions"
	ff "github.com/kkye69/flowforge/internal/graph"
)

// defTask 是定义文件里的一个任务（Run 由内置函数表映射）。
type defTask struct {
	Name    string   `json:"name"`
	Depends []string `json:"depends"`
	Do      string   `json:"do"` // 内置动作名：echo / sleep / fail
	Arg     string   `json:"arg"`
}

type defFile struct {
	Workers int       `json:"workers"`
	Tasks   []defTask `json:"tasks"`
}

func main() {
	var path string
	var workers int
	for i := 1; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "-f", "--file":
			if i+1 < len(os.Args) {
				path = os.Args[i+1]
				i++
			}
		case "-w", "--workers":
			if i+1 < len(os.Args) {
				fmt.Sscanf(os.Args[i+1], "%d", &workers)
				i++
			}
		case "-h", "--help":
			fmt.Println("flowforge -f 流程定义.json [-w 并发数]")
			return
		}
	}

	if path == "" {
		fmt.Println("用法: flowforge -f 流程定义.json")
		fmt.Println("示例见 examples/hello.json")
		os.Exit(2)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读文件失败: %v\n", err)
		os.Exit(1)
	}
	var df defFile
	if err := json.Unmarshal(data, &df); err != nil {
		fmt.Fprintf(os.Stderr, "解析失败: %v\n", err)
		os.Exit(1)
	}
	if workers == 0 {
		workers = df.Workers
	}

	g := ff.New()
	for _, dt := range df.Tasks {
		dt := dt
		run, err := actions.Builtin(dt.Do, dt.Arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "任务 %q: %v\n", dt.Name, err)
			os.Exit(1)
		}
		if err := g.Add(&ff.Task{Name: dt.Name, Depends: dt.Depends, Run: run}); err != nil {
			fmt.Fprintf(os.Stderr, "注册失败: %v\n", err)
			os.Exit(1)
		}
	}

	res, err := g.Run(workers)
	if err != nil {
		fmt.Fprintf(os.Stderr, "执行失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(res.String())
	if len(res.Failed()) > 0 {
		os.Exit(1)
	}
}
