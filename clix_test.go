package clix

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-netcore/core"
)

type testOptions[T any] struct {
	get func() T
}

func (t *testOptions[T]) Get() T {
	if t.get == nil {
		var zero T
		return zero
	}
	return t.get()
}

type testHandler[T any] struct {
	options      *OptionsCollection
	optionsValue IOptionsHandler[T]
	usage        string
	progress     func(T, func([]ICommandProgressHandler))
	invoked      []T
}

func (t *testHandler[T]) Configure() (IOptionsHandler[T], *OptionsCollection) {
	return t.optionsValue, t.options
}

func (t *testHandler[T]) Invoke(value T) []any {
	t.invoked = append(t.invoked, value)
	return []any{value}
}

func (t *testHandler[T]) Progress(value T, action func([]ICommandProgressHandler)) {
	if t.progress != nil {
		t.progress(value, action)
	}
}

func (t *testHandler[T]) Usage() string {
	return t.usage
}

type testHandlerWithError[T any] struct {
	*testHandler[T]
	err error
}

func (t *testHandlerWithError[T]) InvokeWithError(T) ([]any, error) {
	return nil, t.err
}

type testProgress struct {
	name        string
	complete    bool
	disabled    bool
	panicPrint  bool
	panicName   bool
	printCalled int
}

func (t *testProgress) Head() string { return t.name }
func (t *testProgress) Name() string {
	if t.panicName {
		panic("name")
	}
	return t.name
}
func (t *testProgress) Start()         {}
func (t *testProgress) Add(int)        {}
func (t *testProgress) Current() int   { return 0 }
func (t *testProgress) Total() int     { return 1 }
func (t *testProgress) Percent() int   { return 0 }
func (t *testProgress) Error() string  { return "" }
func (t *testProgress) Complete() bool { return t.complete }
func (t *testProgress) Enable() bool   { return !t.disabled }
func (t *testProgress) Print() {
	t.printCalled++
	if t.panicPrint {
		panic("print")
	}
}

type testInvoker struct {
	usage string
	entry func([]string, func([]any))
}

func (t *testInvoker) Entry(args []string, callback func([]any)) {
	if t.entry != nil {
		t.entry(args, callback)
	}
}

func (t *testInvoker) Usage() string { return t.usage }

type testBuilder struct {
	command string
	invoker ICommandInvoker
}

func (t *testBuilder) Build() (string, ICommandInvoker) {
	return t.command, t.invoker
}

type testCommandBuilder struct {
	commands map[string]ICommandInvoker
}

func (t *testCommandBuilder) Build() map[string]ICommandInvoker {
	return t.commands
}

func newTestInvoker() (*CommandInvoker[string], *testHandler[string], *bool, *string) {
	options := core.New[*OptionsCollection]()
	name := ""
	view := false
	value := ""
	options.Add("n", func(argument string) error {
		name = argument
		return nil
	}, "project name", true, true)
	options.Add("view", func(string) error {
		view = true
		return nil
	}, "view mode", false, false)
	options.Add("value", func(argument string) error {
		value = argument
		return nil
	}, "value", false, true)
	handler := &testHandler[string]{
		options: options,
		optionsValue: &testOptions[string]{get: func() string {
			return name + "|" + value
		}},
		usage: "test [options]",
	}
	invoker := core.New[*CommandInvoker[string]](handler)
	return invoker, handler, &view, &value
}

func assertPanic(t *testing.T, action func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	action()
}

func captureStdout(t *testing.T, action func()) string {
	t.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	defer func() {
		os.Stdout = original
	}()
	action()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCommandInvokerExecutesValidOptionsAndCallback(t *testing.T) {
	invoker, handler, view, _ := newTestInvoker()
	var returns []any
	invoker.Entry([]string{"n\tproject one", "view"}, func(values []any) {
		returns = values
	})
	if !*view {
		t.Fatal("view option was not applied")
	}
	if len(handler.invoked) != 1 || handler.invoked[0] != "project one|" {
		t.Fatalf("invocations = %#v", handler.invoked)
	}
	if len(returns) != 1 || returns[0] != "project one|" {
		t.Fatalf("callback returns = %#v", returns)
	}
}

func TestCommandInvokerEntryArgsPreservesSeparatedOptionValues(t *testing.T) {
	invoker, handler, view, _ := newTestInvoker()
	if err := invoker.EntryArgs([]string{"n", "project one", "view"}, nil); err != nil {
		t.Fatalf("EntryArgs error = %v", err)
	}
	if !*view {
		t.Fatal("view option was not applied")
	}
	if len(handler.invoked) != 1 || handler.invoked[0] != "project one|" {
		t.Fatalf("invocations = %#v", handler.invoked)
	}
}

func TestCommandInvokerEntryArgsRejectsMissingValue(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	if err := invoker.EntryArgs([]string{"n"}, nil); err == nil || !strings.Contains(err.Error(), "not found argument") {
		t.Fatalf("EntryArgs error = %v", err)
	}
	if len(handler.invoked) != 0 {
		t.Fatal("handler ran after a missing option value")
	}
}

func TestCommandInvokerPropagatesBusinessError(t *testing.T) {
	expected := errors.New("generation failed")
	_, base, _, _ := newTestInvoker()
	handler := &testHandlerWithError[string]{testHandler: base, err: expected}
	invoker := core.New[*CommandInvoker[string]](handler)
	if err := invoker.EntryWithError([]string{"n\tapp"}, nil); !errors.Is(err, expected) {
		t.Fatalf("EntryWithError error = %v", err)
	}
}

func TestCommandInvokerValidatesBeforeExecutingOptions(t *testing.T) {
	invoker, handler, view, _ := newTestInvoker()
	output := captureStdout(t, func() {
		invoker.Entry([]string{"view"}, nil)
	})
	if *view {
		t.Fatal("option handler ran before required-option validation")
	}
	if len(handler.invoked) != 0 {
		t.Fatal("command ran with a missing required option")
	}
	if !strings.Contains(output, "not found required options -n") {
		t.Fatalf("output = %q", output)
	}
}

func TestCommandInvokerRejectsUnknownAndInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown", args: []string{"unknown"}, want: "don't have option"},
		{name: "missing value", args: []string{"n"}, want: "not found argument"},
		{name: "unexpected value", args: []string{"n app", "view value"}, want: "cannot have parameters"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			invoker, handler, _, _ := newTestInvoker()
			output := captureStdout(t, func() {
				invoker.Entry(test.args, nil)
			})
			if len(handler.invoked) != 0 {
				t.Fatal("command ran after an option validation error")
			}
			if !strings.Contains(output, test.want) {
				t.Fatalf("output = %q, want substring %q", output, test.want)
			}
		})
	}
}

func TestCommandInvokerHelpAndUnconfiguredState(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	output := captureStdout(t, func() {
		invoker.Entry([]string{"h"}, nil)
	})
	if len(handler.invoked) != 0 {
		t.Fatal("help invoked the command")
	}
	if !strings.Contains(output, "available options") || !strings.Contains(output, "[-n]") {
		t.Fatalf("help output = %q", output)
	}
	if !strings.Contains(output, "required arguments") {
		t.Fatalf("help output lacks required marker: %q", output)
	}
	if !strings.Contains(output, "Usage: test [options]") || strings.Contains(output, "gnc") {
		t.Fatalf("help output does not use handler usage: %q", output)
	}
	assertPanic(t, func() {
		(&CommandInvoker[string]{}).Entry(nil, nil)
	})
	assertPanic(t, func() {
		(&CommandInvoker[string]{}).CtorHandler(nil)
	})
}

func TestCommandInvokerHelpSkipsPriorOptionHandlers(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	sideEffects := 0
	handler.options.Add("x", func(string) error {
		sideEffects++
		return nil
	}, "side effect", false, false)

	captureStdout(t, func() {
		invoker.Entry([]string{"x", "h"}, nil)
	})

	if sideEffects != 0 {
		t.Fatalf("help executed %d option side effect(s)", sideEffects)
	}
	if len(handler.invoked) != 0 {
		t.Fatalf("help invoked command %d time(s)", len(handler.invoked))
	}
}

func TestCommandInvokerRejectsMalformedOptionToken(t *testing.T) {
	options := core.New[*OptionsCollection]()
	handler := &testHandler[string]{options: options, usage: "test"}
	invoker := core.New[*CommandInvoker[string]](handler)

	err := invoker.EntryWithError([]string{"-"}, nil)
	if err == nil || !strings.Contains(err.Error(), "invalid option token") {
		t.Fatalf("error = %v", err)
	}
	if len(handler.invoked) != 0 {
		t.Fatal("malformed token invoked the command")
	}

	output := captureStdout(t, func() {
		invoker.Entry([]string{"-"}, nil)
	})
	if !strings.Contains(output, "invalid option token") {
		t.Fatalf("output = %q", output)
	}
}

func TestCommandInvokerRunsProgressOnce(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	progress := &testProgress{name: "waiting", complete: true}
	handler.progress = func(_ string, action func([]ICommandProgressHandler)) {
		action([]ICommandProgressHandler{progress})
		action([]ICommandProgressHandler{&testProgress{name: "duplicate", complete: true}})
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		invoker.Entry([]string{"n app"}, nil)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("command invocation did not finish progress")
	}
	if progress.printCalled == 0 {
		t.Fatal("progress was not printed")
	}
	if len(handler.invoked) != 1 {
		t.Fatalf("invocations = %d", len(handler.invoked))
	}
}

func TestPrintProgressHandlesEmptyNilDuplicateAndPanic(t *testing.T) {
	var empty sync.WaitGroup
	PrintProgress(nil, &empty)
	PrintProgress([]ICommandProgressHandler{}, &empty)

	var nilTask sync.WaitGroup
	nilTask.Add(1)
	PrintProgress([]ICommandProgressHandler{nil}, &nilTask)
	nilTask.Wait()

	var duplicates sync.WaitGroup
	tasks := []ICommandProgressHandler{
		&testProgress{name: "same", complete: true},
		&testProgress{name: "same", complete: true},
	}
	duplicates.Add(len(tasks))
	PrintProgress(tasks, &duplicates)
	duplicates.Wait()

	var panics sync.WaitGroup
	panics.Add(1)
	PrintProgress([]ICommandProgressHandler{&testProgress{name: "panic", complete: false, panicPrint: true, panicName: true}}, &panics)
	panics.Wait()
}

func TestPrintProgressSkipsDisabledTask(t *testing.T) {
	task := &testProgress{name: "disabled", complete: true, disabled: true}
	var complete sync.WaitGroup
	complete.Add(1)
	PrintProgress([]ICommandProgressHandler{task}, &complete)
	complete.Wait()
	if task.printCalled != 0 {
		t.Fatalf("disabled progress printed %d time(s)", task.printCalled)
	}
}

func TestCommandInvokerProgressTimeout(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	handler.progress = func(_ string, action func([]ICommandProgressHandler)) {
		action([]ICommandProgressHandler{&testProgress{name: "never", complete: false}})
	}
	invoker.CtorProgressTimeout(10 * time.Millisecond)

	called := false
	err := invoker.EntryWithError([]string{"n app"}, func([]any) { called = true })
	if !errors.Is(err, ErrProgressWaitTimeout) {
		t.Fatalf("error = %v", err)
	}
	if !called {
		t.Fatal("callback did not receive command results after a progress timeout")
	}
	if len(handler.invoked) != 1 {
		t.Fatalf("invocations = %d", len(handler.invoked))
	}
}

func TestOptionsCollectionValidationAndDeterminism(t *testing.T) {
	options := core.New[*OptionsCollection]()
	options.Add("-n", func(string) error { return nil }, "name", true, true)
	options.Add("view", func(string) error { return nil }, "view", true, false)
	options.Add("n", func(string) error { return nil }, "name updated", true, true)
	missing, ok := options.Check([]string{"view"})
	if ok || missing != "-n" {
		t.Fatalf("missing = %q, ok = %v", missing, ok)
	}
	if missing, ok := options.Check([]string{"n app", "view"}); !ok || missing != "" {
		t.Fatalf("valid check = %q, %v", missing, ok)
	}
	if ok, message := options.HasArgument("n", ""); ok || !strings.Contains(message, "not found argument") {
		t.Fatalf("missing argument result = %v, %q", ok, message)
	}
	if ok, message := options.HasArgument("view", "x"); ok || !strings.Contains(message, "cannot have parameters") {
		t.Fatalf("unexpected argument result = %v, %q", ok, message)
	}
	if ok, message := options.HasArgument("missing", ""); ok || !strings.Contains(message, "unknown option") {
		t.Fatalf("unknown option result = %v, %q", ok, message)
	}
	output := captureStdout(t, func() {
		if err := options.help(""); !errors.Is(err, errHelpRequested) {
			t.Fatalf("help error = %v", err)
		}
	})
	if strings.Index(output, "[-h]") > strings.Index(output, "[-n]") {
		t.Fatalf("help order is not registration order: %q", output)
	}
	if !strings.Contains(output, "Usage: [command] -[option] <argument>") || strings.Contains(output, "gnc") {
		t.Fatalf("empty usage did not use the generic fallback: %q", output)
	}
	assertPanic(t, func() { options.Add(" ", func(string) error { return nil }, "", false, false) })
	assertPanic(t, func() { options.Add("bad", nil, "", false, false) })
	assertPanic(t, func() { options.Add("h", func(string) error { return nil }, "", false, false) })
}

func TestCommandBuilderAndServiceValidation(t *testing.T) {
	first := &testInvoker{usage: "first"}
	builders := []ICommandInvokerBuilder{
		&testBuilder{command: " alpha ", invoker: first},
		&testBuilder{command: "zeta", invoker: &testInvoker{usage: "zeta"}},
	}
	builder := core.New[*CommandBuilder](builders)
	builders[0] = nil
	commands := builder.Build()
	if commands["alpha"] != first || len(commands) != 2 {
		t.Fatalf("commands = %#v", commands)
	}

	assertPanic(t, func() {
		builder := core.New[*CommandBuilder]([]ICommandInvokerBuilder{nil})
		builder.Build()
	})
	assertPanic(t, func() {
		builder := core.New[*CommandBuilder]([]ICommandInvokerBuilder{&testBuilder{invoker: first}})
		builder.Build()
	})
	assertPanic(t, func() {
		builder := core.New[*CommandBuilder]([]ICommandInvokerBuilder{&testBuilder{command: "x"}})
		builder.Build()
	})
	assertPanic(t, func() {
		builder := core.New[*CommandBuilder]([]ICommandInvokerBuilder{&testBuilder{command: "a b", invoker: first}})
		builder.Build()
	})
	assertPanic(t, func() {
		builder := core.New[*CommandBuilder]([]ICommandInvokerBuilder{
			&testBuilder{command: "x", invoker: first},
			&testBuilder{command: "x", invoker: first},
		})
		builder.Build()
	})

	service := core.New[*CommandService]()
	output := captureStdout(t, func() { service.Invoke("", nil) })
	if !strings.Contains(output, "Command List") {
		t.Fatalf("empty command did not open help: %q", output)
	}
	assertPanic(t, func() { service.Ctor4Builder(nil) })
}

func TestCommandServiceCopiesBuilderMapAndReservesHelp(t *testing.T) {
	commands := map[string]ICommandInvoker{
		"alpha": &testInvoker{usage: "alpha"},
	}
	service := core.New[*CommandService](&testCommandBuilder{commands: commands})

	if _, exists := commands["help"]; exists {
		t.Fatal("service injected help into the builder-owned map")
	}
	if len(commands) != 1 {
		t.Fatalf("builder-owned map length = %d, want 1", len(commands))
	}
	assertPanic(t, func() {
		service.Ctor4Builder(&testCommandBuilder{commands: map[string]ICommandInvoker{
			"help": &testInvoker{usage: "custom help"},
		}})
	})
}

func TestCommandServiceInvokeWithError(t *testing.T) {
	service := core.New[*CommandService]()
	if err := service.InvokeWithError("missing", nil); !errors.Is(err, ErrCommandNotFound) {
		t.Fatalf("missing command error = %v", err)
	}

	invoker, handler, _, _ := newTestInvoker()
	service.Ctor4Builder(&testCommandBuilder{commands: map[string]ICommandInvoker{"init": invoker}})
	if err := service.InvokeWithError("init -n app", nil); err != nil {
		t.Fatalf("invoke error = %v", err)
	}
	if len(handler.invoked) != 1 || handler.invoked[0] != "app|" {
		t.Fatalf("invocations = %#v", handler.invoked)
	}
}

func TestCommandServiceInvokeArgsPreservesSeparatedValues(t *testing.T) {
	invoker, handler, _, _ := newTestInvoker()
	service := core.New[*CommandService]()
	service.Ctor4Builder(&testCommandBuilder{commands: map[string]ICommandInvoker{"init": invoker}})
	if err := service.InvokeArgs([]string{"init", "-n", "project one"}, nil); err != nil {
		t.Fatalf("InvokeArgs error = %v", err)
	}
	if len(handler.invoked) != 1 || handler.invoked[0] != "project one|" {
		t.Fatalf("invocations = %#v", handler.invoked)
	}
}

func TestCommandServiceHelpIsSortedAndDispatches(t *testing.T) {
	called := 0
	builder := &testCommandBuilder{commands: map[string]ICommandInvoker{
		"zeta": &testInvoker{usage: "last"},
		"alpha": &testInvoker{usage: "first", entry: func(_ []string, callback func([]any)) {
			called++
			if callback != nil {
				callback([]any{"ok"})
			}
		}},
	}}
	service := core.New[*CommandService]()
	service.Ctor4Builder(builder)
	output := captureStdout(t, func() { service.Invoke("help", nil) })
	if strings.Index(output, "alpha") > strings.Index(output, "zeta") {
		t.Fatalf("help output is not sorted: %q", output)
	}
	var returns []any
	service.Invoke("alpha -n app", func(values []any) { returns = values })
	if called != 1 || len(returns) != 1 || returns[0] != "ok" {
		t.Fatalf("called = %d, returns = %#v", called, returns)
	}
	output = captureStdout(t, func() { service.Invoke("missing", nil) })
	if !strings.Contains(output, "command not found") {
		t.Fatalf("unknown command output = %q", output)
	}
}

func TestCommandServicePreservesOptionValues(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{name: "hyphen", line: "init -n my-project", want: "my-project|"},
		{name: "equals", line: "init -n=my-project", want: "my-project|"},
		{name: "spaces", line: "init -n my project -view", want: "my project|"},
		{name: "double dash", line: "init --n my-project", want: "my-project|"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			invoker, handler, _, _ := newTestInvoker()
			service := core.New[*CommandService]()
			service.Ctor4Builder(&testCommandBuilder{commands: map[string]ICommandInvoker{"init": invoker}})
			service.Invoke(test.line, nil)
			if len(handler.invoked) != 1 || handler.invoked[0] != test.want {
				t.Fatalf("invocations = %#v, want %q", handler.invoked, test.want)
			}
		})
	}
}
