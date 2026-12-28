/*
SPDX-License-Identifier: Apache-2.0
*/

package ovmf

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSevHashTableSizes(t *testing.T) {
	assert.Equal(t, binary.Size(SevHashTableEntry{}), sevHashTableEntrySize)
	assert.Equal(t, binary.Size(SevHashTable{}), sevHashTableSize)
}
