// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import "errors"

// Sentinel errors for decompression and compression.
var (
	// ErrEmptyInput is returned when the input slice or stream is empty.
	ErrEmptyInput = errors.New("empty input")

	// ErrInputOverrun is returned when the decoder reads past the end of input.
	ErrInputOverrun = errors.New("input overrun")

	// ErrOutputOverrun is returned when the decoder would write past the output buffer.
	ErrOutputOverrun = errors.New("output overrun")

	// ErrLookBehindUnderrun is returned when a back-reference points before the start of the output.
	ErrLookBehindUnderrun = errors.New("lookbehind underrun")

	// ErrUnexpectedEOF is returned when compressed input ends before the decoder/ can read the next instruction.
	ErrUnexpectedEOF = errors.New("unexpected end of input")

	// ErrOptionsRequired is returned when decompression options are nil or OutLen is negative.
	ErrOptionsRequired = errors.New("options required: OutLen must be set")

	// ErrInputTooLarge is returned when a reader API reads more than MaxInputSize bytes.
	ErrInputTooLarge = errors.New("input exceeds MaxInputSize")

	// ErrCompressInternal indicates that the compressor encountered an internal invariant violation.
	// Callers can identify it with errors.Is.
	ErrCompressInternal = errors.New("internal compressor error")

	// ErrCompressBufferTooSmall is returned when the output buffer is too small.
	ErrCompressBufferTooSmall = errors.New("compression output buffer too small")
)
