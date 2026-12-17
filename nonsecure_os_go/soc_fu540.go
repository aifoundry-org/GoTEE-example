// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build riscv64 && !etsoc1

package main

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/sifive/fu540"
)

//go:linkname hwinit runtime/goos.Hwinit1
func hwinit() {
	fu540.RV64.InitSupervisor()
}
