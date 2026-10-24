// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

// DecompressOptions configures decompression.
type DecompressOptions struct {
	// OutLen is the maximum decoded size and output buffer length.
	OutLen int

	// MaxInputSize limits bytes read by reader APIs; non-positive values disable the limit.
	MaxInputSize int
}

// DefaultDecompressOptions returns options with the given maximum output size and no input limit.
func DefaultDecompressOptions(outLen int) *DecompressOptions {
	return &DecompressOptions{OutLen: outLen}
}

// CompressOptions configures compression. Level 0 or 1 selects fast LZO1X-1;
// levels 2–9 select LZO1X-999.
// Values below 0 are treated as 0, and values above 9 as 9.
type CompressOptions struct {
	// Level selects the compression algorithm and search depth.
	Level int
}

// DefaultCompressOptions returns options for fast compression (level 1).
func DefaultCompressOptions() *CompressOptions {
	return &CompressOptions{Level: 1}
}
