// Copyright 2017 syzkaller project authors. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.

//go:build syz_target && syz_os_darwin
// +build syz_target,syz_os_darwin

package sys

import _ "github.com/google/syzkaller/sys/darwin/gen"
