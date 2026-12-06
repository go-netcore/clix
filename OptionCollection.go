// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

type OptionsCollection struct {
	options  map[string]func(string) error
	usage    map[string]string
	required map[string]bool
	hasArg   map[string]bool
	order    []string
}

func (t *OptionsCollection) Ctor() {
	t.options = make(map[string]func(string) error)
	t.usage = make(map[string]string)
	t.required = make(map[string]bool)
	t.hasArg = make(map[string]bool)
	t.order = make([]string, 0)
	t.options["h"] = t.help
	t.usage["h"] = "show help"
	t.hasArg["h"] = false
	t.order = append(t.order, "h")
}

func (t *OptionsCollection) Add(opt string, handler func(string) error, usage string, required, hasArg bool) {
	t.ensureInitialized()
	opt = normalizeOption(opt)
	if opt == "" {
		panic("option name cannot be empty")
	}
	if opt == "h" {
		panic("option [-h] is reserved")
	}
	if strings.IndexFunc(opt, unicode.IsSpace) >= 0 {
		panic("option name cannot contain whitespace")
	}
	if handler == nil {
		panic("option handler cannot be nil")
	}
	if _, exists := t.options[opt]; !exists {
		t.order = append(t.order, opt)
	}
	t.options[opt] = handler
	t.usage[opt] = usage
	t.required[opt] = required
	t.hasArg[opt] = hasArg
}

func (t *OptionsCollection) Get(opt string) (func(string) error, bool) {
	t.ensureInitialized()
	f, ok := t.options[opt]
	return f, ok
}

func (t *OptionsCollection) Check(args []string) (string, bool) {
	t.ensureInitialized()
	present := make(map[string]bool)
	for _, v := range args {
		option, _, valid := splitOptionToken(v)
		if valid && option != "" {
			present[option] = true
		}
	}
	missing := make([]string, 0)
	for _, option := range t.order {
		if t.required[option] && !present[option] {
			missing = append(missing, "-"+option)
		}
	}
	return strings.Join(missing, ","), len(missing) == 0
}

func (t *OptionsCollection) HasArgument(opt, arg string) (bool, string) {
	t.ensureInitialized()
	opt = normalizeOption(opt)
	hasArgument, exists := t.hasArg[opt]
	if !exists {
		return false, fmt.Sprintf("unknown option [-%s]", opt)
	}
	if hasArgument && arg == "" {
		return false, fmt.Sprintf("not found argument for option [-%s]", opt)
	}
	if !hasArgument && arg != "" {
		return false, fmt.Sprintf("option [-%s] cannot have parameters", opt)
	}
	return true, ""
}

func (t *OptionsCollection) argumentRequired(opt string) bool {
	t.ensureInitialized()
	return t.hasArg[normalizeOption(opt)]
}

func (t *OptionsCollection) help(s string) error {
	t.ensureInitialized()
	fmt.Println()
	fmt.Println("available options of the command:")
	for _, option := range t.order {
		kind := "optional arguments"
		if t.required[option] {
			kind = "required arguments"
		}
		usage := t.usage[option]
		if usage == "" {
			usage = "no description"
		}
		fmt.Printf("  %-8s - %s : %s", "[-"+option+"]", usage, kind)
		fmt.Println()
	}
	if strings.TrimSpace(s) == "" {
		s = "[command] -[option] <argument>"
	}
	fmt.Println("Usage: " + s)
	return errHelpRequested
}

var errHelpRequested = errors.New("help requested")

func (t *OptionsCollection) ensureInitialized() {
	if t.options == nil || t.usage == nil || t.required == nil || t.hasArg == nil {
		t.Ctor()
		return
	}
	if len(t.order) == 0 {
		t.order = append(t.order, "h")
		if _, exists := t.options["h"]; !exists {
			t.options["h"] = t.help
			t.hasArg["h"] = false
			t.usage["h"] = "show help"
		}
	}
}

func normalizeOption(option string) string {
	return strings.TrimLeft(strings.TrimSpace(option), "-")
}

func splitOptionToken(token string) (string, string, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", "", true
	}
	if strings.Trim(token, "-") == "" {
		return "", "", false
	}
	token = strings.TrimLeft(token, "-")
	if index := strings.Index(token, "="); index >= 0 {
		name := normalizeOption(token[:index])
		if name == "" {
			return "", "", false
		}
		return name, strings.TrimSpace(token[index+1:]), true
	}
	index := strings.IndexFunc(token, unicode.IsSpace)
	if index < 0 {
		name := normalizeOption(token)
		return name, "", name != ""
	}
	name := normalizeOption(token[:index])
	return name, strings.TrimSpace(token[index:]), name != ""
}
