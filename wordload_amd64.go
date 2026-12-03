//go:build amd64

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import "unsafe"

// loadLE16Buffer reads a little-endian uint16 from the high-compression window.
// Callers ensure pos leaves at least two bytes in the buffer.
func loadLE16Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint16 {
	return *(*uint16)(unsafe.Pointer(&buffer[pos]))
}

// loadLE32Buffer reads a little-endian uint32 from the high-compression window.
// Callers ensure pos leaves at least four bytes in the buffer.
func loadLE32Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint32 {
	return *(*uint32)(unsafe.Pointer(&buffer[pos]))
}

// loadLE64Buffer reads a little-endian uint64 from the high-compression window.
// Callers ensure pos leaves at least eight bytes in the buffer.
func loadLE64Buffer(buffer *[hcBufferGuardSize]byte, pos int) uint64 {
	return *(*uint64)(unsafe.Pointer(&buffer[pos]))
}

// loadLE64Slice reads a little-endian uint64 from a byte slice.
// Callers ensure pos leaves at least eight bytes in data.
func loadLE64Slice(data []byte, pos int) uint64 {
	return *(*uint64)(unsafe.Pointer(&data[pos]))
}
