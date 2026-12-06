// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package clix

type ICommandHandler[T any] interface {
	Configure() (IOptionsHandler[T], *OptionsCollection)
	Invoke(T) []any
	Progress(T, func([]ICommandProgressHandler))
	Usage() string
}
