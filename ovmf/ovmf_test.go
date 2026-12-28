/*
Copyright Edgeless Systems GmbH
Copyright 2022- IBM Inc. All rights reserved

SPDX-License-Identifier: Apache-2.0
*/

package ovmf

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFromBytes(t *testing.T) {
	for _, path := range []string{
		"../guest/testdata/ovmf_img_1.bin",
		"../guest/testdata/ovmf_img_2.bin",
		"../guest/testdata/ovmf_AmdSev_suffix.bin",
	} {
		t.Run(path, func(t *testing.T) {
			fromFile, err := New(path)
			require.NoError(t, err)

			data, err := os.ReadFile(path)
			require.NoError(t, err)
			fromBytes, err := NewFromBytes(data)
			require.NoError(t, err)

			assert.Equal(t, fromFile, fromBytes)
		})
	}
}

func TestNewFromBytesInvalid(t *testing.T) {
	for name, data := range map[string][]byte{
		"empty":     nil,
		"too small": make([]byte, 16),
		"no footer": make([]byte, 4096),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewFromBytes(data)
			assert.Error(t, err)
		})
	}
}

func TestLittleEndianBytes(t *testing.T) {
	testCases := map[string]struct {
		input  [16]byte
		output [16]byte
	}{
		"success": {
			input:  [16]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15},
			output: [16]byte{0x03, 0x02, 0x01, 0x00, 0x05, 0x04, 0x07, 0x06, 0x08, 0x09, 0x10, 0x11, 0x12, 0x13, 0x14, 0x15},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			output := LittleEndianBytes(tc.input)
			assert.True(t, bytes.Equal(tc.output[:], output[:]), fmt.Sprintf("expected %x, got %x", tc.output, output))
		})
	}
}
