// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build etsoc1

package main

import (
	_ "unsafe"

	_ "github.com/usbarmory/tamago/soc/aifoundry/etsoc1"
	"github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"
)

//go:linkname hwinit runtime/goos.Hwinit1
func hwinit() {
	maxion.RV64.InitSupervisor()
}
