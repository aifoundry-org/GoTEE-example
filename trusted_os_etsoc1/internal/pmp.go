// Copyright (c) The GoTEE authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package gotee

import (
	"github.com/usbarmory/tamago/riscv64"
	"github.com/usbarmory/tamago/soc/aifoundry/etsoc1/maxion"

	"github.com/usbarmory/GoTEE/monitor"

	"github.com/usbarmory/GoTEE-example/mem"
)

const (
	smStart = mem.SecureStart
	smEnd   = mem.SecureDMAStart + mem.SecureDMASize
)

func configurePMP(ctx *monitor.ExecCtx, _ int) (err error) {
	// The applet and main OS used in GoTEE-example, for the ET-SoC-1, are
	// TamaGo unikernels which require only read access to the CLINT
	// machine timer, their console output is relayed by the Security
	// Monitor.
	//
	// The UART and SP mailbox are shared with the Security Monitor and
	// therefore not granted.

	// PMP entry 0 is the null pointer guard (see maxion.GuardNull), locked
	// at boot, which voids the context memory grant set by the monitor at
	// entries 0 and 1 (entry 1 would start at the guard address), so the
	// grant is set again right after the locked entries.
	i, err := firstUnlocked()

	if err != nil {
		return
	}

	// grant execution context access to its own memory

	if err = maxion.RV64.WritePMP(i, uint64(ctx.Memory.Start()), false, false, false, riscv64.PMP_A_OFF, false); err != nil {
		return
	}
	i += 1

	if err = maxion.RV64.WritePMP(i, uint64(ctx.Memory.End()), true, true, true, riscv64.PMP_A_TOR, false); err != nil {
		return
	}
	i += 1

	// grant CLINT read access (mtime)

	if err = maxion.RV64.WritePMP(i, maxion.CLINT_BASE, false, false, false, riscv64.PMP_A_OFF, false); err != nil {
		return
	}
	i += 1

	if err = maxion.RV64.WritePMP(i, maxion.CLINT_BASE+0x10000, true, false, false, riscv64.PMP_A_TOR, false); err != nil {
		return
	}
	i += 1

	// protect Security Monitor

	if err = maxion.RV64.WritePMP(i, smStart, false, false, false, riscv64.PMP_A_OFF, false); err != nil {
		return
	}
	i += 1

	if err = maxion.RV64.WritePMP(i, smEnd, false, false, false, riscv64.PMP_A_TOR, false); err != nil {
		return
	}

	return
}

// firstUnlocked returns the index of the first PMP entry which is not locked.
func firstUnlocked() (i int, err error) {
	var l bool

	for ; ; i++ {
		if _, _, _, _, _, l, err = maxion.RV64.ReadPMP(i); err != nil || !l {
			return
		}
	}
}
