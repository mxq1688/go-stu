# Go 构建与打包

## go build

```bash
go build [-o 输出名] [编译标记] [包路径]
go build -o /go/bin/app
```

不带参数时编译当前目录的 `main` 包。若 `main` 包只有一个文件，下面三条命令等价：

```bash
go build
go build .
go build main.go
```

多个文件同属一个 `main` 包时，必须用 `go build .`：只写 `go build main.go` 会漏掉同包其他文件，报未定义符号。

指定其他目录的入口：

```bash
go build ./cmd/server
```

### 常用参数

| 参数 | 作用 |
| --- | --- |
| `-o 文件` | 指定输出文件名或路径 |
| `-v` | 显示被编译的包 |
| `-x` | 打印执行的编译命令 |
| `-mod=mod\|vendor\|readonly` | 模块模式行为：有 `vendor/` 且 go 版本 ≥1.14 时默认 `vendor`，否则默认 `readonly` |
| `-tags 标签` | 指定构建标签 |
| `-trimpath` | 去掉二进制中的本地路径，便于复现构建 |
| `-ldflags "-s -w"` | 去掉符号表和调试信息，减小体积 |
| `-race` | 开启竞态检测（仅开发调试用） |

`-i` 已废弃并移除，不要再使用；依赖本来就会自动缓存。

### 输出位置和文件名

| 模式 | 输出位置 | 默认文件名 |
| --- | --- | --- |
| 模块模式 | 当前目录 | import 路径最后一段（通常是目录名），如 `./cmd/server` → `server` |
| GOPATH 模式 | 当前目录 | 目录名 |
| `go install` | `$GOBIN`（默认 `$GOPATH/bin`） | import 路径最后一段，而不是包名 `main` |

需要放到固定位置时用 `-o` 指定，不要依赖默认值。

## 跨平台编译

只需设置 `GOOS`、`GOARCH`、`CGO_ENABLED` 三个环境变量：

```bash
GOOS=linux   GOARCH=amd64 go build -o myapp-linux-amd64
GOOS=darwin  GOARCH=arm64 go build -o myapp-darwin-arm64
GOOS=windows GOARCH=amd64 go build -o myapp-windows-amd64.exe
```

常用取值：

| 变量 | 取值 |
| --- | --- |
| `GOOS` | `darwin`、`linux`、`windows`、`freebsd` |
| `GOARCH` | `amd64`、`arm64`、`386`、`arm` |
| `CGO_ENABLED` | `0` 纯 Go 静态编译；`1` 允许调用 C |

线上部署一般用：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o app
```

## vendor 目录

```bash
go mod vendor          # 依赖复制到 vendor/
go build -mod=vendor   # 强制使用 vendor 中的依赖
```

用途：离线构建、把依赖版本纳入版本库、保证团队成员构建结果一致。有 `vendor/` 时，Go 1.14+ 的 `go build` 会自动优先使用它。
