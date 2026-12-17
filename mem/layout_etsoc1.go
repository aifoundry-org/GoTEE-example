// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build etsoc1

package mem

import (
	"github.com/usbarmory/tamago/dma"
)

// AI Foundry ET-SoC-1 Maxion memory layout.
//
// The Maxion cores see the card DRAM at 0x80_0000_0000, of which the SP
// firmware assigns [0x80_0800_0000, 0x88_0000_0000) to the Maxion (on 32 GiB
// cards), the regions mirror the sifive_u layout at the start of it.
const (
	// Secure Monitor
	SecureStart = 0x80_1800_0000
	SecureSize  = 0x03f00000 // 63MB

	// Secure Monitor DMA
	SecureDMAStart = 0x80_1cf0_0000
	SecureDMASize  = 0x00100000 // 1MB

	// Secure Monitor Applet
	AppletStart = 0x80_1d00_0000
	AppletSize  = 0x02000000 // 32MB

	// Main OS
	NonSecureStart = 0x80_0800_0000
	NonSecureSize  = 0x10000000 // 256MB
)

const textStartWord = 0x010db303

var (
	AppletRegion    *dma.Region
	NonSecureRegion *dma.Region
)

func Init() {
	AppletRegion, _ = dma.NewRegion(AppletStart, AppletSize, false)
	AppletRegion.Reserve(AppletSize, 0)

	NonSecureRegion, _ = dma.NewRegion(NonSecureStart, NonSecureSize, false)
	NonSecureRegion.Reserve(NonSecureSize, 0)
}
