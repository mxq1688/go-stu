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
│   ├── main.go         入口
│   └── src/            依赖包（uuid）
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

`gopath/` 就是 GOPATH，入口 `main.go` 放根目录，依赖包放 `gopath/src`。Go 1.16 起默认模块模式，需显式关闭：

```bash
cd gopath
GO111MODULE=off GOPATH=$PWD go run main.go
```

注意 `go install` 要求包在 `src` 的子目录下（有非空的 import 路径），`gopath/` 根目录和 `src` 根目录都会报 `no install location`。

也可以让 direnv 自动切换（`gopath/.envrc` 已建好）：

```bash
brew install direnv
echo 'eval "$(direnv hook zsh)"' >> ~/.zshrc && exec zsh
cd gopath && direnv allow
```

之后进入 `gopath/` 自动设置 `GOPATH=$PWD` 和 `GO111MODULE=off`，离开自动恢复。

这个模式现在只能**运行已有代码**，不能装包：

- `GO111MODULE=off` 会禁用模块功能，`go get` 直接报 `modules disabled by GO111MODULE=off`
- Go 1.18 起，模块外也不再支持 `go get`
- 第三方库只能手动放进 `gopath/src`（含全部依赖），或放进 `vendor/`
- 别把 `GOPATH` 写进 `~/.zshrc`，会影响其他 module 项目

新代码一律用 module 模式，GOPATH 模式只用于理解历史和跑老项目。

## 运行

```bash
cd go-syntax && go test ./...        # 跑通所有示例
cd go-syntax && go test -v ./basics  # 查看某个主题的输出
cd go-syntax && go doc ./collections # 查看包的文档

cd module/mod && go run hello.go main.go # 访问 :8000
cd module/mod && go run http.go          # 访问 :8000/index
cd module/mod_test && go run main.go
```

- `module/mod/` 有 3 个 `main`，只能按文件运行，服务都占 `:8000`，不要同时启动。
- `module/webrtc/` 是未完成的草稿。

