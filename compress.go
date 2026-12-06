// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import (
	"math"
	"slices"
)

// Encoder owns reusable LZO1X-999 compression state.
// The zero value is ready to use.
// An Encoder must not be copied after first use or used concurrently.
type Encoder struct {
	dict *hcCompressorDict
}

// NewEncoder creates an encoder that allocates its LZO1X-999 dictionary
// on the first level 2–9 compression call and retains it for reuse.
func NewEncoder() *Encoder {
	return &Encoder{}
}

// Compress compresses src with LZO1X. A nil opts selects level 1.
func Compress(src []byte, opts *CompressOptions) ([]byte, error) {
	if opts == nil {
		opts = DefaultCompressOptions()
	}

	level := max(opts.Level, 0)

	if level <= 1 {
		required, err := checkedCompressedSize(len(src))
		if err != nil {
			return nil, err
		}

		buf := acquireCompressBuffer(required)
		tmp := compress1xFast(buf.data[:0], src)
		result := make([]byte, len(tmp))
		copy(result, tmp)
		releaseCompressBuffer(buf)

		return result, nil
	}

	return compress999Level(src, min(level, 9))
}

// CompressInto compresses src into caller-provided dst and returns dst[:n].
//
// dst must have at least the number of bytes returned by [MaxCompressedSize] for len(src).
// src and dst must not overlap.
func CompressInto(src, dst []byte, opts *CompressOptions) ([]byte, error) {
	required := MaxCompressedSize(len(src))
	if required < 0 || len(dst) < required {
		return nil, ErrCompressBufferTooSmall
	}

	return appendCompress(dst[:0:required], src, opts)
}

// CompressInto compresses src into caller-provided dst using reusable encoder state.
//
// dst must have at least the number of bytes returned by [MaxCompressedSize] for len(src).
// src and dst must not overlap.
func (e *Encoder) CompressInto(src, dst []byte, opts *CompressOptions) ([]byte, error) {
	required := MaxCompressedSize(len(src))
	if required < 0 || len(dst) < required {
		return nil, ErrCompressBufferTooSmall
	}

	return e.appendCompress(dst[:0:required], src, opts)
}

// AppendCompress appends compressed src to dst and returns the extended slice.
// src and dst must not overlap.
func AppendCompress(dst, src []byte, opts *CompressOptions) ([]byte, error) {
	required, err := checkedCompressedSize(len(src))
	if err != nil {
		return nil, err
	}

	start := len(dst)

	end, err := checkedAppendSize(start, required)
	if err != nil {
		return nil, err
	}

	dst = slices.Grow(dst, required)
	dst = dst[:end]

	out, err := appendCompress(dst[start:start:end], src, opts)
	if err != nil {
		return dst[:start], err
	}

	return dst[:start+len(out)], nil
}

// AppendCompress appends compressed src to dst using reusable encoder state.
// src and dst must not overlap.
func (e *Encoder) AppendCompress(dst, src []byte, opts *CompressOptions) ([]byte, error) {
	required, err := checkedCompressedSize(len(src))
	if err != nil {
		return nil, err
	}

	start := len(dst)

	end, err := checkedAppendSize(start, required)
	if err != nil {
		return nil, err
	}

	dst = slices.Grow(dst, required)
	dst = dst[:end]

	out, err := e.appendCompress(dst[start:start:end], src, opts)
	if err != nil {
		return dst[:start], err
	}

	return dst[:start+len(out)], nil
}

// MaxCompressedSize returns the worst-case LZO stream size for an input length.
// It returns -1 when srcLen is negative or the result cannot fit in an int.
func MaxCompressedSize(srcLen int) int {
	if srcLen < 0 {
		return -1
	}

	size := srcLen + srcLen/16
	if size < srcLen || size > math.MaxInt-67 {
		return -1
	}

	return size + 67
}

// checkedCompressedSize returns the allocation size or the established buffer-size error.
func checkedCompressedSize(srcLen int) (int, error) {
	required := MaxCompressedSize(srcLen)
	if required < 0 {
		return 0, ErrCompressBufferTooSmall
	}

	return required, nil
}

// checkedAppendSize returns the total slice length if dstLen+required fits in an int.
func checkedAppendSize(dstLen, required int) (int, error) {
	if dstLen < 0 || required < 0 || required > math.MaxInt-dstLen {
		return 0, ErrCompressBufferTooSmall
	}

	return dstLen + required, nil
}

// appendCompress compresses src into dst
// using a pooled dictionary for high-compression levels.
func appendCompress(dst, src []byte, opts *CompressOptions) ([]byte, error) {
	if opts == nil {
		opts = DefaultCompressOptions()
	}

	level := opts.Level
	level = max(level, 0)

	if level <= 1 {
		return compress1xFast(dst, src), nil
	}

	level = min(level, 9)
	dict := acquireCompressorDict()

	defer releaseCompressorDict(dict)

	outLen, err := compress999NoAlloc(src, dst[:cap(dst)], dict, level)
	if err != nil {
		return nil, err
	}

	return dst[:outLen], nil
}

// appendCompress compresses src into dst using e's
// reusable dictionary for high-compression levels.
func (e *Encoder) appendCompress(dst, src []byte, opts *CompressOptions) ([]byte, error) {
	if opts == nil {
		opts = DefaultCompressOptions()
	}

	level := max(opts.Level, 0)
	if level <= 1 {
		return compress1xFast(dst, src), nil
	}

	if e.dict == nil {
		e.dict = &hcCompressorDict{}
	}

	outLen, err := compress999NoAlloc(src, dst[:cap(dst)], e.dict, min(level, 9))
	if err != nil {
		return nil, err
	}

	return dst[:outLen], nil
}

// opcodeByte packs an opcode fragment to one byte as required by LZO bit layout.
// Callers pass values whose low 8 bits are the serialized representation.
func opcodeByte(v int) byte {
	// #nosec G115 -- LZO opcodes intentionally encode only low 8 bits.
	return byte(v & 0xff)
}
