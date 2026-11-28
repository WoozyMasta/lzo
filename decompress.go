// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import (
	"io"
	"math"
	"unsafe"
)

// maxZeroExtendedChunks limits zero-extension runs
// so malformed inputs cannot overflow run-length reconstruction math.
const maxZeroExtendedChunks = math.MaxInt/255 - 2

// Decompress decompresses the first LZO1X block in src.
//
// Bytes after the block terminator are ignored;
// use [DecompressN] to retrieve the number of bytes consumed.
func Decompress(src []byte, opts *DecompressOptions) ([]byte, error) {
	dst, err := makeDecompressBuffer(opts)
	if err != nil {
		return nil, err
	}

	out, _, err := DecompressNInto(src, dst)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// DecompressInto decompresses the first LZO1X block in src into dst
// and returns the decoded bytes.
//
// Bytes after the block terminator are ignored;
// use [DecompressN] to retrieve the number of bytes consumed.
func DecompressInto(src []byte, dst []byte) ([]byte, error) {
	out, _, err := DecompressNInto(src, dst)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// DecompressNInto decompresses the first LZO1X block in src into dst
// and returns the decoded bytes, the number of input bytes consumed,
// and an error. nRead is 0 on error.
func DecompressNInto(src []byte, dst []byte) ([]byte, int, error) {
	if len(src) == 0 {
		return nil, 0, ErrEmptyInput
	}

	outWritten, inConsumed, err := decompressCore(src, dst)
	if err != nil {
		return nil, 0, err
	}

	return dst[:outWritten], inConsumed, nil
}

// DecompressN decompresses the first LZO1X block in src and returns the decoded bytes,
// the number of input bytes consumed, and an error.
// Use nRead to advance to following data or concatenated blocks.
func DecompressN(src []byte, opts *DecompressOptions) ([]byte, int, error) {
	dst, err := makeDecompressBuffer(opts)
	if err != nil {
		return nil, 0, err
	}

	return DecompressNInto(src, dst)
}

// DecompressFromReader reads the complete compressed input into memory,
// then decodes its first block with [Decompress].
func DecompressFromReader(r io.Reader, opts *DecompressOptions) ([]byte, error) {
	if opts == nil || opts.OutLen < 0 {
		return nil, ErrOptionsRequired
	}

	src, err := readCompressedStream(r, opts.MaxInputSize)
	if err != nil {
		return nil, err
	}

	return Decompress(src, opts)
}

// DecompressFromReaderInto reads the complete compressed input into memory
// and decodes its first block into dst[:opts.OutLen].
// It returns [ErrOutputOverrun] if that prefix does not fit in dst.
func DecompressFromReaderInto(r io.Reader, dst []byte, opts *DecompressOptions) ([]byte, error) {
	if opts == nil || opts.OutLen < 0 {
		return nil, ErrOptionsRequired
	}

	if len(dst) < opts.OutLen {
		return nil, ErrOutputOverrun
	}

	src, err := readCompressedStream(r, opts.MaxInputSize)
	if err != nil {
		return nil, err
	}

	return DecompressInto(src, dst[:opts.OutLen])
}

// readCompressedStream reads a complete compressed stream with an optional size limit.
func readCompressedStream(r io.Reader, maxInputSize int) ([]byte, error) {
	var (
		src []byte
		err error
	)

	if maxInputSize > 0 {
		limit := int64(maxInputSize)
		if limit < 1<<63-1 {
			limit++
		}

		limited := io.LimitedReader{R: r, N: limit}
		src, err = io.ReadAll(&limited)
	} else {
		src, err = io.ReadAll(r)
	}

	if err != nil {
		return nil, err
	}

	if maxInputSize > 0 && len(src) > maxInputSize {
		return nil, ErrInputTooLarge
	}

	return src, nil
}

// makeDecompressBuffer validates options and allocates destination buffer for decode.
func makeDecompressBuffer(opts *DecompressOptions) ([]byte, error) {
	if opts == nil {
		return nil, ErrOptionsRequired
	}

	outLen := opts.OutLen
	if outLen < 0 {
		return nil, ErrOptionsRequired
	}

	return make([]byte, outLen), nil
}

// decompressCore decompresses LZO1X data from src into dst using a state machine.
// It writes starting at dst[0] and returns (bytes written, input bytes consumed, nil) on success.
// On stream terminator it returns (outputOffset, inputOffset, nil). On error it returns (0, 0, err).
func decompressCore(src, dst []byte) (outWritten, inConsumed int, err error) {
	if len(src) == 0 {
		return 0, 0, ErrEmptyInput
	}

	var (
		inst      byte
		state     int
		nextState int
		matchLen  int
		matchDist int
		inPos     int
		outPos    int
	)

	inst, err = readCompressedByte(src, &inPos)
	if err != nil {
		return 0, 0, err
	}

	// First byte can encode an initial literal run directly; otherwise it becomes
	// the first instruction in the main decode loop.
	switch {
	case inst >= 22:
		if err := copyLiteralRun(src, &inPos, dst, &outPos, int(inst)-17); err != nil {
			return 0, 0, err
		}

		state = 4

	case inst >= 18:
		nextState = int(inst - 17)
		if err := copyLiteralRun(src, &inPos, dst, &outPos, nextState); err != nil {
			return 0, 0, err
		}

		state = nextState
	}

	for {
		// `inst` is already loaded for the very first iteration.
		if inPos > 1 || state > 0 {
			if inPos >= len(src) {
				return 0, 0, ErrUnexpectedEOF
			}

			inst = src[inPos]
			inPos++
		}

		switch {
		case inst >= markerM2:
			b, err := readCompressedByte(src, &inPos)
			if err != nil {
				return 0, 0, err
			}

			matchDist = (int(b) << 3) + ((int(inst) >> 2) & 0x7) + 1
			matchLen = (int(inst) >> 5) + 1
			nextState = int(inst & 0x03)

		case inst >= markerM3:
			matchLen = int(inst&0x1f) + 2
			if matchLen == 2 {
				ext, err := readZeroExtendedChunks(src, &inPos)
				if err != nil {
					return 0, 0, err
				}

				tail, err := readCompressedByte(src, &inPos)
				if err != nil {
					return 0, 0, err
				}

				matchLen += ext*255 + 31 + int(tail)
			}

			v16, err := readCompressedLE16(src, &inPos)
			if err != nil {
				return 0, 0, err
			}

			matchDist = (int(v16) >> 2) + 1
			nextState = int(v16 & 0x03)

		case inst >= markerM4:
			matchLen = int(inst&0x7) + 2
			if matchLen == 2 {
				ext, err := readZeroExtendedChunks(src, &inPos)
				if err != nil {
					return 0, 0, err
				}

				tail, err := readCompressedByte(src, &inPos)
				if err != nil {
					return 0, 0, err
				}

				matchLen += ext*255 + 7 + int(tail)
			}

			v16, err := readCompressedLE16(src, &inPos)
			if err != nil {
				return 0, 0, err
			}

			baseDist := ((int(inst) & 0x8) << 11) + (int(v16) >> 2)
			if baseDist == 0 {
				// Stream terminator is encoded as M4 with distance=0 and length=3.
				if matchLen != 3 {
					return 0, 0, ErrInputOverrun
				}

				return outPos, inPos, nil
			}

			matchDist = baseDist + 0x4000
			nextState = int(v16 & 0x03)

		default:
			if state == 0 {
				// In state 0, this opcode form encodes a literal-run length directly
				// (with optional zero-extension for long runs).
				runLen := int(inst) + 3
				if runLen == 3 {
					ext, err := readZeroExtendedChunks(src, &inPos)
					if err != nil {
						return 0, 0, err
					}

					tail, err := readCompressedByte(src, &inPos)
					if err != nil {
						return 0, 0, err
					}

					runLen += ext*255 + 15 + int(tail)
				}

				if err := copyLiteralRun(src, &inPos, dst, &outPos, runLen); err != nil {
					return 0, 0, err
				}

				// Keep historical behavior: a plain literal-run stream without terminator is malformed.
				if inPos >= len(src) {
					return 0, 0, ErrInputOverrun
				}

				state = 4

				continue
			}

			// In non-zero states this opcode form is a short back-reference and
			// needs one trailing byte to complete distance bits.
			tail, err := readCompressedByte(src, &inPos)
			if err != nil {
				return 0, 0, err
			}

			nextState = int(inst & 0x03)

			switch {
			case state != 4:
				// General short-match form: fixed length 2, distance starts at 1.
				matchDist = (int(inst) >> 2) + (int(tail) << 2) + 1
				matchLen = 2

			default:
				// Special short-match form used after a 4-literal tail.
				matchDist = shortMatchBaseOffset + 1 + (int(inst) >> 2) + (int(tail) << 2)
				matchLen = 3
			}
		}

		matchPos := outPos - matchDist
		if matchPos < 0 {
			return 0, 0, ErrLookBehindUnderrun
		}

		if matchLen > len(dst)-outPos {
			return 0, 0, ErrOutputOverrun
		}

		copyBackRefUnchecked(dst, outPos, matchPos, matchDist, matchLen)

		outPos += matchLen
		if nextState > 0 {
			if err := copyLiteralRun(src, &inPos, dst, &outPos, nextState); err != nil {
				return 0, 0, err
			}
		}

		state = nextState
	}
}

// readCompressedByte reads one byte from src at *inPos and advances *inPos.
func readCompressedByte(src []byte, inPos *int) (byte, error) {
	if *inPos >= len(src) {
		return 0, ErrInputOverrun
	}

	b := src[*inPos]
	*inPos++

	return b, nil
}

// readCompressedLE16 reads one little-endian uint16 from src at *inPos and advances *inPos by 2.
func readCompressedLE16(src []byte, inPos *int) (uint16, error) {
	if *inPos < 0 || *inPos > len(src)-2 {
		return 0, ErrInputOverrun
	}

	lo := uint16(src[*inPos])
	hi := uint16(src[*inPos+1])
	*inPos += 2

	return lo | hi<<8, nil
}

// readZeroExtendedChunks consumes consecutive zero bytes and returns their count.
// Long zero runs (from long M3/M4 matches) are scanned 8 bytes at a time.
func readZeroExtendedChunks(src []byte, inPos *int) (int, error) {
	start := *inPos
	if start < 0 || start > len(src) {
		return 0, ErrInputOverrun
	}

	i := start

	for len(src)-i >= 8 {
		if *(*uint64)(unsafe.Pointer(&src[i])) != 0 {
			break
		}

		i += 8
	}

	for i < len(src) && src[i] == 0 {
		i++
	}

	*inPos = i

	count := i - start
	if count > maxZeroExtendedChunks {
		return 0, ErrInputOverrun
	}

	return count, nil
}

// copyBackRefUnchecked expands a back-reference after bounds have been validated.
// If dist < length, newly written bytes become source for the rest of the match.
func copyBackRefUnchecked(dst []byte, outputPos, matchPos, dist, length int) {
	if dist >= length {
		copy(dst[outputPos:outputPos+length], dst[matchPos:matchPos+length])

		return
	}

	copy(dst[outputPos:outputPos+dist], dst[matchPos:outputPos])

	copied := dist
	for copied < length {
		n := copy(dst[outputPos+copied:outputPos+length], dst[outputPos:outputPos+copied])
		copied += n
	}
}

// copyLiteralRun copies `n` bytes from src[*inPos:] to dst[*outPos:] and advances both pointers.
func copyLiteralRun(src []byte, inPos *int, dst []byte, outPos *int, n int) error {
	if n == 0 {
		return nil
	}

	if n < 0 || *inPos < 0 || n > len(src)-*inPos {
		return ErrInputOverrun
	}

	if *outPos < 0 || n > len(dst)-*outPos {
		return ErrOutputOverrun
	}

	copy(dst[*outPos:*outPos+n], src[*inPos:*inPos+n])

	*inPos += n
	*outPos += n

	return nil
}
