//go:build !amd64

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import "encoding/binary"

// loadLE16Buffer reads a little-endian uint16 from the high-compression window.
func loadLE16Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint16 {
	return binary.LittleEndian.Uint16(buffer[pos:])
}

// loadLE32Buffer reads a little-endian uint32 from the high-compression window.
func loadLE32Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint32 {
	return binary.LittleEndian.Uint32(buffer[pos:])
}

// loadLE64Buffer reads a little-endian uint64 from the high-compression window.
func loadLE64Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint64 {
	return binary.LittleEndian.Uint64(buffer[pos:])
}

// loadLE64Slice reads a little-endian uint64 from a byte slice.
func loadLE64Slice(data []byte, pos int) uint64 {
	return binary.LittleEndian.Uint64(data[pos:])
}
