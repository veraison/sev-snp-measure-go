/*
SPDX-License-Identifier: Apache-2.0
*/

package cpuid

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetCpuSig(t *testing.T) {
	testCases := map[string]struct {
		spec              CpuSpec
		expectedSig       int
		expectedErrSubstr string
	}{
		"cpu signature": {
			spec:        CpuSignature(0xa00f11),
			expectedSig: 0xa00f11,
		},
		"qemu cpu model": {
			spec:        QemuCpuModel("EPYC-Milan"),
			expectedSig: 0xa00f11,
		},
		"qemu cpu model turin": {
			spec:        QemuCpuModel("EPYC-Turin"),
			expectedSig: 0xb00f00,
		},
		"family, model and stepping": {
			spec:        CpuFMS(25, 1, 1),
			expectedSig: 0xa00f11,
		},
		"family below 0xf": {
			spec:        CpuFMS(6, 0x55, 4),
			expectedSig: 0x50654,
		},
		"empty spec": {
			expectedErrSubstr: "specify one of",
		},
		"multiple specs": {
			spec: CpuSpec{
				CpuSignature: CpuSignature(1).CpuSignature,
				QemuCpuModel: QemuCpuModel("EPYC").QemuCpuModel,
			},
			expectedErrSubstr: "specify only one of",
		},
		"unknown qemu cpu model": {
			spec:              QemuCpuModel("EPYC-Unknown"),
			expectedErrSubstr: `unknown QEMU CPU model "EPYC-Unknown"`,
		},
		"incomplete family, model and stepping": {
			spec:              CpuSpec{CpuFamily: CpuFMS(25, 1, 1).CpuFamily},
			expectedErrSubstr: "must all be set",
		},
		"family out of range": {
			spec:              CpuFMS(0xf+0x100, 0, 0),
			expectedErrSubstr: "out of range",
		},
		"model out of range": {
			spec:              CpuFMS(25, 0x100, 0),
			expectedErrSubstr: "out of range",
		},
		"stepping out of range": {
			spec:              CpuFMS(25, 0, 0x10),
			expectedErrSubstr: "out of range",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			sig, err := GetCpuSig(tc.spec)
			if tc.expectedErrSubstr != "" {
				require.ErrorContains(t, err, tc.expectedErrSubstr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expectedSig, sig)
		})
	}
}
