/*
Copyright Edgeless Systems GmbH
Copyright 2022- IBM Inc. All rights reserved

SPDX-License-Identifier: Apache-2.0
*/

package cpuid

import (
	"errors"
	"fmt"
)

func cpuSig(family int, model int, stepping int) int {
	var familyLow, familyHigh, modelLow, modelHigh, steppingLow int

	if family > 0xf {
		familyLow = 0xf
		familyHigh = (family - 0x0f) & 0xff
	} else {
		familyLow = family
		familyHigh = 0
	}

	modelLow = model & 0xf
	modelHigh = (model >> 4) & 0xf

	steppingLow = stepping & 0xf

	return ((familyHigh << 20) |
		(modelHigh << 16) |
		(familyLow << 8) |
		(modelLow << 4) |
		steppingLow)
}

var CpuSigs = map[string]int{
	"EPYC":          cpuSig(23, 1, 2),
	"EPYC-v1":       cpuSig(23, 1, 2),
	"EPYC-v2":       cpuSig(23, 1, 2),
	"EPYC-IBPB":     cpuSig(23, 1, 2),
	"EPYC-v3":       cpuSig(23, 1, 2),
	"EPYC-v4":       cpuSig(23, 1, 2),
	"EPYC-Rome":     cpuSig(23, 49, 0),
	"EPYC-Rome-v1":  cpuSig(23, 49, 0),
	"EPYC-Rome-v2":  cpuSig(23, 49, 0),
	"EPYC-Rome-v3":  cpuSig(23, 49, 0),
	"EPYC-Milan":    cpuSig(25, 1, 1),
	"EPYC-Milan-v1": cpuSig(25, 1, 1),
	"EPYC-Milan-v2": cpuSig(25, 1, 1),
	"EPYC-Genoa":    cpuSig(25, 17, 0),
	"EPYC-Genoa-v1": cpuSig(25, 17, 0),
	"EPYC-Genoa-v2": cpuSig(25, 17, 0),
	"EPYC-Turin":    cpuSig(26, 0, 0),
}

// CpuSpec specifies the guest vCPU in one of the ways sev-snp-measure accepts:
// a CPUID signature (--vcpu-sig), a QEMU CPU model (--vcpu-type) or
// family, model and stepping (--vcpu-family, --vcpu-model, --vcpu-stepping).
// Use CpuSignature, QemuCpuModel or CpuFMS to create one.
type CpuSpec struct {
	CpuSignature *uint32
	QemuCpuModel *string
	CpuFamily    *uint32
	CpuModel     *uint32
	CpuStepping  *uint32
}

// CpuSignature specifies the vCPU by its CPUID signature.
func CpuSignature(sig uint32) CpuSpec {
	return CpuSpec{CpuSignature: &sig}
}

// QemuCpuModel specifies the vCPU by a QEMU CPU model listed in CpuSigs.
func QemuCpuModel(model string) CpuSpec {
	return CpuSpec{QemuCpuModel: &model}
}

// CpuFMS specifies the vCPU by its family, model and stepping.
func CpuFMS(family uint32, model uint32, stepping uint32) CpuSpec {
	return CpuSpec{CpuFamily: &family, CpuModel: &model, CpuStepping: &stepping}
}

// GetCpuSig returns the CPUID signature of the vCPU specified by spec.
// Exactly one way of specifying the vCPU must be set.
func GetCpuSig(spec CpuSpec) (int, error) {
	hasSig := spec.CpuSignature != nil
	hasModel := spec.QemuCpuModel != nil
	hasFMS := spec.CpuFamily != nil || spec.CpuModel != nil || spec.CpuStepping != nil

	suppliedSpecs := 0
	for _, supplied := range []bool{hasSig, hasModel, hasFMS} {
		if supplied {
			suppliedSpecs++
		}
	}
	if suppliedSpecs == 0 {
		return 0, errors.New("specify one of CPU signature, QEMU CPU model or family, model and stepping")
	}
	if suppliedSpecs > 1 {
		return 0, errors.New("specify only one of CPU signature, QEMU CPU model or family, model and stepping")
	}

	switch {
	case hasSig:
		return int(*spec.CpuSignature), nil
	case hasModel:
		signature, ok := CpuSigs[*spec.QemuCpuModel]
		if !ok {
			return 0, fmt.Errorf("unknown QEMU CPU model %q", *spec.QemuCpuModel)
		}
		return signature, nil
	default:
		if spec.CpuFamily == nil || spec.CpuModel == nil || spec.CpuStepping == nil {
			return 0, errors.New("CPU family, model and stepping must all be set")
		}
		family, model, stepping := *spec.CpuFamily, *spec.CpuModel, *spec.CpuStepping
		// the fields of the CPUID signature hold a family up to 0xf+0xff,
		// a model up to 0xff and a stepping up to 0xf
		if family > 0xf+0xff || model > 0xff || stepping > 0xf {
			return 0, fmt.Errorf("CPU family %d, model %d or stepping %d out of range", family, model, stepping)
		}
		return cpuSig(int(family), int(model), int(stepping)), nil
	}
}
