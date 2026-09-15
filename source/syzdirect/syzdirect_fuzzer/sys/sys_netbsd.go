// Copyright 2017 syzkaller project authors. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.

//go:build syz_target && syz_os_netbsd
// +build syz_target,syz_os_netbsd

package sys

import _ "github.com/google/syzkaller/sys/netbsd/gen"
