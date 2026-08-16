# flowforge

CI 脚本写长了就变成一团线性的 `&&`，谁依赖谁全靠你脑子里那张图。flowforge 让你把任务画成 DAG：声明「A 跑完才能跑 B」，剩下的并发调度、失败就砍掉下游，它替你管。

写个 JSON 描述依赖，一条命令跑起来：

```bash
flowforge -f examples/hello.json
```

输出长这样：

```
OK   拉代码
OK   跑测试
OK   构建
OK   打包
OK   通知
```

## 定义文件长啥样

```json
{
  "workers": 4,
  "tasks": [
    { "name": "拉代码", "do": "echo", "arg": "git pull 完了" },
    { "name": "跑测试", "depends": ["拉代码"], "do": "sleep", "arg": "200ms" },
    { "name": "构建", "depends": ["跑测试"], "do": "echo", "arg": "build ok" }
  ]
}
```

- `workers`：最大并发数，不填就一次性全开
- `depends`：依赖的任务名，都成功后才轮到它
- `do`：内置动作 `echo` / `sleep` / `fail`（自己写流程的话 import 这个包，传 `Run func(Ctx) error` 就行）

## 失败会怎样

某个任务 `Run` 返回 error，它自己标 FAIL，所有依赖它的下游直接 SKIP 不执行——不会白跑，也不会因为上游挂了还硬跑下游把场面搞得更乱。

## 几个实现上的选择

- 拓扑排序用 Kahn 算法，顺手就能检测环（忘了写依赖闭环会直接报错而不是死锁）。
- 任务并发跑，共享数据走 `Ctx.SetValue/Value`，带锁。
- 取消用 `context` 风格的 `Done()` 通道，长跑任务 periodic 检查就能及时收手。

## License

MIT
