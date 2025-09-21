// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package cli

type ICommandService interface {
	Invoke(cmd string, callback func(returns []any))
}
