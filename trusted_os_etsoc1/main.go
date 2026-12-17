// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"runtime"
	_ "unsafe"

	"github.com/usbarmory/tamago/board/aifoundry/maxion"
	"github.com/usbarmory/tamago/dma"

	"github.com/usbarmory/GoTEE-example/mem"
	"github.com/usbarmory/GoTEE-example/trusted_os_etsoc1/cmd"
	"github.com/usbarmory/GoTEE-example/trusted_os_etsoc1/internal"
	"github.com/usbarmory/GoTEE-example/util"
)

// This example embeds the Trusted Applet and Main OS ELF binaries within the
// Trusted OS executable, using Go embed package.
//
// The Trusted OS runs in M-mode on the ET-SoC-1 Maxion hart 0, as loaded and
// started by the SP firmware boot stub (e.g. `et-maxion boot`).

//go:embed assets/trusted_applet.elf
var taELF []byte

//go:embed assets/nonsecure_os_go.elf
var osELF []byte

//go:linkname ramStart runtime/goos.RamStart
var ramStart uint64 = mem.SecureStart

//go:linkname ramSize runtime/goos.RamSize
var ramSize uint64 = mem.SecureSize

func init() {
	log.SetFlags(log.Ltime)
	log.SetOutput(os.Stdout)

	mem.Init()
	dma.Init(mem.SecureDMAStart, mem.SecureDMASize)

	cmd.Banner = fmt.Sprintf("%s/%s (%s) • TEE Security Monitor (M-mode)", runtime.GOOS, runtime.GOARCH, runtime.Version())

	gotee.TA = taELF
	gotee.OS = osELF
}

func main() {
	gotee.Console = util.NewScreenConsole()
	cmd.SerialConsole(maxion.Console)

	log.Printf("SM says goodbye")
}
