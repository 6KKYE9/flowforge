package actions

import (
	"errors"
	"fmt"
	"time"

	ff "github.com/kkye69/flowforge/internal/graph"
)

// Builtin 把定义文件里的动作名映射成可执行函数。
func Builtin(name, arg string) (func(ff.Ctx) error, error) {
	switch name {
	case "echo":
		return func(ctx ff.Ctx) error {
			fmt.Println("[echo]", arg)
			return nil
		}, nil
	case "sleep":
		var d time.Duration = time.Second
		if arg != "" {
			if parsed, err := time.ParseDuration(arg); err == nil {
				d = parsed
			}
		}
		return func(ctx ff.Ctx) error {
			select {
			case <-time.After(d):
				return nil
			case <-ctx.Done():
				return errors.New("被取消")
			}
		}, nil
	case "fail":
		return func(ctx ff.Ctx) error {
			return errors.New("动作 fail 故意失败: " + arg)
		}, nil
	default:
		return nil, fmt.Errorf("未知动作 %q", name)
	}
}
