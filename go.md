# Go 环境与模块管理

## gvm 多版本管理

项目地址：<https://github.com/moovweb/gvm>

安装 gvm 时需要能访问 GitHub，先设置代理（以 ClashX 为例）：

```bash
export http_proxy=http://127.0.0.1:7890
export https_proxy=http://127.0.0.1:7890
```

常用命令：

```bash
gvm listall                  # 列出可安装的 Go 版本（联网）
gvm list                     # 列出本机已安装的版本
gvm install go1.18.2 -B      # -B：直接下载官方预编译二进制（快，需要网络）
gvm install go1.18.2         # 不加 -B：从源码编译（慢，但适合旧版本）
gvm use go1.18.2             # 当前终端生效
gvm use go1.18.2 --default   # 设为默认
```

版本号按 `gvm listall` / `gvm list` 的结果替换。本机当前 `go` 是 `/usr/local/go` 的 1.22.5，gvm 里只装了 go1.16、go1.18。

### 切换版本后统一 GOPATH

gvm 的 `gvm use` 会加载 `~/.gvm/environments/<版本>`，用文件里的 `GOPATH` 覆盖当前值，所以只在 `.zshrc` 里 `export GOPATH` 不够。要让所有版本统一，改法二选一：

```bash
# 1. 批量替换所有版本的环境文件（文件里的写法是 export GOPATH; GOPATH="..."）
sed -i '' 's|GOPATH=.*|GOPATH="$HOME/go"|' ~/.gvm/environments/*
# 2. 或只改当前版本的环境
gvm pkgenv
```

只在 `.zshrc` 里设置的写法（仅影响终端启动时的默认值，执行 `gvm use` 后会被覆盖）：

```bash
[[ -s "/Users/meng/.gvm/scripts/gvm" ]] && source "/Users/meng/.gvm/scripts/gvm"
export GOPATH="$HOME/go"
export GOBIN="$GOPATH/bin"
export PATH="$PATH:$GOBIN"
```

## go env 配置

```bash
go env                     # 查看全部配置
go env GOPATH GO111MODULE  # 查看指定项
go env -w GO111MODULE=on   # 写入配置（持久化）
export GO111MODULE=on      # 只对当前终端生效
```

## GO111MODULE 的三种取值

| 取值 | 行为 |
| --- | --- |
| `on` | 强制模块模式，即使在 `GOPATH/src` 下也忽略 GOPATH 查找依赖 |
| `off` | 关闭模块，忽略 `go.mod`，从 `GOPATH/src` 找依赖 |
| `auto` | 有 `go.mod`，或目录不在 `GOPATH/src` 下时用模块模式；否则用 GOPATH 模式（Go 1.16 起默认 `on`，`auto` 基本不用了） |

结论：**有 `go.mod` 就是模块模式**，与目录是否在 `GOPATH/src` 下无关。

## GOPATH 模式（传统模式）

- 代码必须放在 `$GOPATH/src/<包路径>` 下
- 依赖下载到 `$GOPATH/src`，没有版本管理
- 本仓库的 `gopath/src/no_mod/` 是这种模式的示例，运行时要关闭模块：

```bash
cd gopath && GO111MODULE=off go run src/no_mod/main.go
```

注意：从 Go 1.18 起，`go get` 在模块外（GOPATH 模式）已不再支持，会直接报错；GOPATH 模式现在只能运行/构建已有代码。

## 模块模式（推荐）

代码不需要放在 GOPATH 下。

```bash
go mod init 模块名      # 生成 go.mod
```

### 下载依赖

```bash
go mod tidy     # 根据 import 自动增删依赖（最常用）
go mod download # 按 go.mod 中的 require 下载
go get 包@版本   # 添加/升级依赖，同时更新 go.mod
```

依赖统一缓存在 `$GOPATH/pkg/mod`，下载缓存位于 `$GOPATH/pkg/mod/cache/download`。

### 常用命令

| 命令 | 作用 |
| --- | --- |
| `go mod graph` | 打印模块依赖图 |
| `go mod verify` | 校验依赖是否被篡改 |
| `go mod why 包` | 查某依赖为什么被引入 |
| `go mod vendor` | 把依赖复制到 `vendor/`，用于离线构建和锁定版本 |
| `go clean -modcache` | 清空模块缓存 |

### 升级依赖

```bash
go list -m -u all        # 查看可升级的依赖
go get -u                # 升级到最新次要版本/补丁
go get -u=patch          # 只升级补丁版本
go get 包@v1.2.3         # 升级到指定版本
```

### go get 的变化

- Go 1.17 以前：`go get` = 拉取代码 + 编译安装
- Go 1.18 起：只修改 `go.mod`/`go.sum`，不编译不安装，构建用 `go build`/`go install`

## 老项目迁移到模块模式

```bash
cd 项目目录
go mod init 模块名   # 生成 go.mod
go mod tidy          # 补全依赖
go build             # 构建验证
```
