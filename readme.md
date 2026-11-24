# Go 学习笔记

按依赖管理模式分成 `module/` 和 `gopath/` 两个顶层目录，`go-syntax/` 是主教程。

```
go-stu/
├── go-syntax/          基础语法，一个主题一个包
├── module/             其余 module 模式示例
│   ├── mod/            net/http、html/template、子包调用
│   ├── mod_test/       gin 示例
│   └── webrtc/         WebRTC 草稿，未完成，无法编译
├── gopath/             GOPATH 模式
│   └── src/no_mod/     没有 go.mod 的示例
├── go.md               环境配置笔记
└── go打包.md           打包笔记
```

## go-syntax 学习顺序

每个主题是一个独立的 Go 包，示例写在 `example_test.go` 里，用 `go test` 验证输出。

| 包 | 内容 |
| --- | --- |
| `basics` | 变量常量、iota、if/switch、循环 |
| `collections` | 数组、切片、map、手写 HashMap |
| `functions` | 函数、多返回值、闭包、回调、可变参数 |
| `types` | 结构体、方法、指针接收者、接口 |
| `errors` | error 值、自定义错误、defer、panic/recover |
| `packages` | 自定义子包 `greet/`、导入和导出规则 |
| `concurrency` | goroutine、channel、select、消息队列 |

## module 示例

| 目录 | 内容 |
| --- | --- |
| `module/mod/` | 标准库 Web 示例，含 3 个 `main` |
| `module/mod_test/` | 引入 gin 的 module 示例 |
| `module/webrtc/` | 实验代码，编译不过 |

## GOPATH 模式

`gopath/src/no_mod/` 没有 `go.mod`，需要关闭 module 模式运行，或把 `gopath/` 设为 `GOPATH`。

## 运行

```bash
cd go-syntax && go test ./...        # 跑通所有示例
cd go-syntax && go test -v ./basics  # 查看某个主题的输出
cd go-syntax && go doc ./collections # 查看包的文档

cd module/mod && go run hello.go main.go # 访问 :8000
cd module/mod && go run http.go          # 访问 :8000/index
cd module/mod_test && go run main.go

cd gopath && GO111MODULE=off go run src/no_mod/main.go
```

- `module/mod/` 有 3 个 `main`，只能按文件运行，服务都占 `:8000`，不要同时启动。
- `module/webrtc/` 是未完成的草稿。

## 环境

Go 1.22.5（macOS arm64），gvm 用法见 [go.md](go.md)。
