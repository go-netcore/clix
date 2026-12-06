# GO-NETCORE 命令行框架 clix

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/clix.svg)](https://pkg.go.dev/github.com/go-netcore/clix)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](https://github.com/go-netcore/clix/blob/main/LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/clix.svg?style=flat-square)](https://github.com/go-netcore/clix/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`clix` 是 GO-NETCORE 的强类型命令行应用框架，提供命令注册、参数解析、选项校验、稳定帮助输出、业务错误传播和带超时边界的进度渲染。它不负责监听进程信号、加载配置文件或决定进程退出码；调用方负责宿主生命周期和退出策略。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/clix)
- [指南](https://doc.go-netcore.net/cn/clix)
- [源码仓库](https://github.com/go-netcore/clix)

## 使用要求

- Go 1.21 或更高版本。
- 依赖 `github.com/go-netcore/core v1.0.2` 或兼容版本。
- 命令处理器的 `Configure` 应在服务开始处理请求前完成；命令表构建后不应再修改。
- 并发调用处理器时，处理器和代码中共享的可变状态由调用方同步。

## 安装

```bash
go get github.com/go-netcore/clix@v0.9.4
```

> `v0.9.4` 是当前生产基线；生产项目应显式固定模块版本。

## 快速开始

```go
package main

import (
	"fmt"
	"os"

	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
)

type stringOptions struct {
	value string
}

func (t *stringOptions) Get() string {
	return t.value
}

type greetHandler struct {
	options *clix.OptionsCollection
	values  *stringOptions
}

func (t *greetHandler) Configure() (clix.IOptionsHandler[string], *clix.OptionsCollection) {
	t.options.Add("n", func(value string) error {
		t.values.value = value
		return nil
	}, "person to greet", true, true)
	return t.values, t.options
}

func (t *greetHandler) Invoke(name string) []any {
	fmt.Printf("hello, %s\n", name)
	return []any{name}
}

func (t *greetHandler) Progress(string, func([]clix.ICommandProgressHandler)) {}

func (t *greetHandler) Usage() string {
	return "greet -n <name>"
}

type greetBuilder struct {
	invoker clix.ICommandInvoker
}

func (t *greetBuilder) Build() (string, clix.ICommandInvoker) {
	return "greet", t.invoker
}

func main() {
	handler := &greetHandler{
		options: core.New[*clix.OptionsCollection](),
		values:  &stringOptions{},
	}
	invoker := core.New[*clix.CommandInvoker[string]](handler)
	builder := core.New[*clix.CommandBuilder]([]clix.ICommandInvokerBuilder{
		&greetBuilder{invoker: invoker},
	})
	service := core.New[*clix.CommandService](builder)

	if err := service.InvokeArgs(os.Args[1:], nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

运行：

```bash
go run . greet -n Ada
go run . greet -n "Ada Lovelace"
go run . greet -h
go run . help
```

## 主要能力

- `CommandBuilder` 收集 `ICommandInvokerBuilder`，拒绝空命令、重复命令、nil invoker 和包含空白的命令名。
- `CommandService` 安装内置 `help`，支持字符串入口 `Invoke` / `InvokeWithError` 和 argv 入口 `InvokeArgs`。
- `CommandInvoker[T]` 将 `ICommandHandler[T]` 与 `OptionsCollection` 绑定，在产生副作用前完成未知选项、参数形态和必需选项校验。
- `OptionsCollection.Add` 声明选项名称、处理函数、帮助文本、是否必需和是否接收参数；帮助及缺失项按注册顺序输出。
- `ICommandHandlerWithError[T]` 把业务错误返回给 `InvokeWithError` / `EntryWithError`。
- 进度处理器在命令执行期间由独立协程渲染，默认最多等待 5 秒；可通过 `CtorProgressTimeout` 覆盖。

## 参数与错误

推荐用 `InvokeArgs(os.Args[1:], callback)` 处理真实进程参数。它保留 argv 边界，`-n` 后的带空格值不会被重新拆分。字符串入口支持 `-name value`、`-name=value` 和 `--name value`。

```go
err := service.InvokeArgs([]string{"greet", "-n", "Ada Lovelace"}, nil)
if err != nil {
	// 根据应用策略映射为退出码
}
```

旧接口 `Invoke` 和 `Entry` 为兼容保留，会把诊断直接输出到标准输出。生产程序应优先使用返回错误的接口。

## 生命周期与并发

- 在开始处理命令前完成 handler 配置和命令表构建。`CommandService` 会快照构建结果；构建后继续修改原始 map 不影响服务。
- `CommandInvoker` 和 handler 实例自身的并发安全由实现负责。
- `ICommandProgressHandler` 的 `Add`、`Start`、`Error` 与渲染读取之间必须同步；渲染器会隔离 panic，但不会替调用方消除数据竞争。
- 进度等待超时不会强制终止永久阻塞的 `Print`。实现应保证 `Print` 可返回并及时报告 `Complete`。

## 当前限制

- 不提供子命令、命令别名、短/长选项语义差异、自动补全和配置文件参数。
- 字符串入口只实现简化的 shell 风格解析，不处理命令替换、转义和复杂 quoting；生产入口应使用 `InvokeArgs`。
- 以空格分隔且值本身以 `-` 开头时无法与下一个选项区分，应使用 `-name=-value`。
- 不提供 context 级命令取消；长任务需要在 handler 内实现超时和取消。
- 帮助和 usage 文本为固定英文模板，不支持国际化或终端宽度自适应。

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
