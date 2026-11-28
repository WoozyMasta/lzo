// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import (
	"bytes"
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

// countingReader generates bytes and tracks how much input was read.
type countingReader struct {
	n int
}

// Read fills p with deterministic bytes and records the number of bytes read.
func (r *countingReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(i)
	}

	r.n += len(p)

	return len(p), nil
}

// TestDecompress_OptionsRequired verifies that decompression APIs reject missing options.
func TestDecompress_OptionsRequired(t *testing.T) {
	_, err := Decompress([]byte{0x11, 0x00}, nil)
	if !errors.Is(err, ErrOptionsRequired) {
		t.Fatalf("expected ErrOptionsRequired, got %v", err)
	}

	_, err = DecompressFromReader(strings.NewReader("\x00"), nil)
	if !errors.Is(err, ErrOptionsRequired) {
		t.Fatalf("expected ErrOptionsRequired (reader), got %v", err)
	}
}

// TestDecompressFromReader_NegativeOutLenBeforeRead verifies options before consuming input.
func TestDecompressFromReader_NegativeOutLenBeforeRead(t *testing.T) {
	const input = "invalid options must not consume input"

	reader := strings.NewReader(input)

	_, err := DecompressFromReader(reader, &DecompressOptions{OutLen: -1})
	if !errors.Is(err, ErrOptionsRequired) {
		t.Fatalf("expected ErrOptionsRequired, got %v", err)
	}

	if reader.Len() != len(input) {
		t.Fatalf("read %d bytes before validating OutLen", len(input)-reader.Len())
	}
}

// TestDecompress_EmptyInput verifies that an empty compressed block returns ErrEmptyInput.
func TestDecompress_EmptyInput(t *testing.T) {
	_, err := Decompress(nil, DefaultDecompressOptions(0))
	if !errors.Is(err, ErrEmptyInput) {
		t.Fatalf("expected ErrEmptyInput, got %v", err)
	}
}

// TestDecompress_OutputCanBeShorterThanOutLen verifies that OutLen is a maximum output size.
func TestDecompress_OutputCanBeShorterThanOutLen(t *testing.T) {
	data := bytes.Repeat([]byte("short-output"), 32)

	cmp, err := Compress(data, nil)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	out, err := Decompress(cmp, DefaultDecompressOptions(len(data)+256))
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}

	if !bytes.Equal(out, data) {
		t.Fatalf("decoded output mismatch: got=%d want=%d", len(out), len(data))
	}
}

// TestDecompress_CanonicalLZO1XStream verifies decoding of a documented LZO1X stream.
func TestDecompress_CanonicalLZO1XStream(t *testing.T) {
	// Canonical stream from the lzokay-rs documentation; expands to 512 zero bytes.
	compressed := []byte{0x12, 0x00, 0x20, 0x00, 0xdf, 0x00, 0x00, 0x11, 0x00, 0x00}

	out, err := Decompress(compressed, DefaultDecompressOptions(512))
	if err != nil {
		t.Fatalf("Decompress failed: %v", err)
	}

	if !bytes.Equal(out, make([]byte, 512)) {
		t.Fatal("decoded output mismatch")
	}
}

// TestDecompress_TruncatedInputAlwaysFails
// verifies that truncated compressed streams are rejected.
func TestDecompress_TruncatedInputAlwaysFails(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), 256)

	cmp, err := Compress(data, &CompressOptions{Level: 9})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	if len(cmp) < 4 {
		t.Fatalf("compressed data unexpectedly short: %d", len(cmp))
	}

	maxCut := min(32, len(cmp)-1)
	for cut := 1; cut <= maxCut; cut++ {
		truncated := cmp[:len(cmp)-cut]

		_, decErr := Decompress(truncated, DefaultDecompressOptions(len(data)))
		if decErr == nil {
			t.Fatalf("expected error for cut=%d", cut)
		}
	}
}

// TestDecompress_OutLenTooSmall verifies that output exceeding OutLen is rejected.
func TestDecompress_OutLenTooSmall(t *testing.T) {
	data := bytes.Repeat([]byte("AABBCCDDEEFF"), 512)

	cmp, err := Compress(data, &CompressOptions{Level: 5})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	_, err = Decompress(cmp, DefaultDecompressOptions(len(data)-1))
	if err == nil {
		t.Fatal("expected decompression error with too small OutLen")
	}

	if !errors.Is(err, ErrInputOverrun) && !errors.Is(err, ErrOutputOverrun) {
		t.Fatalf("unexpected error for too small OutLen: %v", err)
	}
}

// TestDecompress_MatchOutputLengthOverflow32Bit verifies oversized matches fail without panicking.
func TestDecompress_MatchOutputLengthOverflow32Bit(t *testing.T) {
	if strconv.IntSize != 32 {
		t.Skip("requires 32-bit int overflow")
	}

	const precedingMatches = 38

	src := make([]byte, 0, 1+238+precedingMatches*2+1+maxZeroExtendedChunks+3)
	src = append(src, 255)
	src = append(src, bytes.Repeat([]byte{0x41}, 238)...)

	for range precedingMatches {
		src = append(src, markerM2, 0)
	}

	src = append(src, markerM3)
	src = append(src, make([]byte, maxZeroExtendedChunks)...)
	src = append(src, 255, 0, 0)

	_, err := DecompressInto(src, make([]byte, 512))
	if !errors.Is(err, ErrOutputOverrun) {
		t.Fatalf("expected ErrOutputOverrun, got %v", err)
	}
}

// TestDecompressFromReader_MaxInputSize
// verifies rejection when reader input exceeds its configured limit.
func TestDecompressFromReader_MaxInputSize(t *testing.T) {
	data := bytes.Repeat([]byte("xyz"), 200)

	cmp, err := Compress(data, nil)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	opts := DefaultDecompressOptions(len(data))
	opts.MaxInputSize = len(cmp) - 1
	_, err = DecompressFromReader(bytes.NewReader(cmp), opts)

	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}
}

// TestDecompressFromReader_MaxInputSizeBoundsRead
// verifies that reading stops at the limit plus one byte.
func TestDecompressFromReader_MaxInputSizeBoundsRead(t *testing.T) {
	const maxInputSize = 1024

	reader := &countingReader{}
	opts := DefaultDecompressOptions(0)
	opts.MaxInputSize = maxInputSize

	_, err := DecompressFromReader(reader, opts)
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}

	if reader.n != maxInputSize+1 {
		t.Fatalf("read %d bytes, want %d", reader.n, maxInputSize+1)
	}
}

// TestDecompressFromReader_MaxInputSizeAllowsExactLimit
// verifies that input at the limit is accepted.
func TestDecompressFromReader_MaxInputSizeAllowsExactLimit(t *testing.T) {
	data := bytes.Repeat([]byte("exact-limit"), 100)

	cmp, err := Compress(data, nil)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	opts := DefaultDecompressOptions(len(data))
	opts.MaxInputSize = len(cmp)

	out, err := DecompressFromReader(bytes.NewReader(cmp), opts)
	if err != nil {
		t.Fatalf("DecompressFromReader failed: %v", err)
	}

	if !bytes.Equal(out, data) {
		t.Fatal("decoded output mismatch")
	}
}

// TestDecompressFromReaderInto_ReusesCallerBuffer
// verifies decoding into caller-owned memory.
func TestDecompressFromReaderInto_ReusesCallerBuffer(t *testing.T) {
	data := bytes.Repeat([]byte("reader-into"), 1024)

	cmp, err := Compress(data, &CompressOptions{Level: 5})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	dst := make([]byte, len(data)+32)
	opts := DefaultDecompressOptions(len(data))
	opts.MaxInputSize = len(cmp)

	out, err := DecompressFromReaderInto(bytes.NewReader(cmp), dst, opts)
	if err != nil {
		t.Fatalf("DecompressFromReaderInto failed: %v", err)
	}

	if !bytes.Equal(out, data) {
		t.Fatal("decoded output mismatch")
	}

	if len(out) > 0 && &out[0] != &dst[0] {
		t.Fatal("DecompressFromReaderInto should return a slice over provided destination buffer")
	}
}

// TestDecompressFromReaderInto_ValidatesDestinationBeforeRead
// verifies that an undersized dst is rejected before I/O.
func TestDecompressFromReaderInto_ValidatesDestinationBeforeRead(t *testing.T) {
	reader := &countingReader{}
	_, err := DecompressFromReaderInto(reader, make([]byte, 7), DefaultDecompressOptions(8))

	if !errors.Is(err, ErrOutputOverrun) {
		t.Fatalf("expected ErrOutputOverrun, got %v", err)
	}

	if reader.n != 0 {
		t.Fatalf("read %d bytes before destination validation", reader.n)
	}
}

// TestDecompressFromReaderInto_MaxInputSizeBoundsRead
// verifies that reader input is limited before decoding.
func TestDecompressFromReaderInto_MaxInputSizeBoundsRead(t *testing.T) {
	const maxInputSize = 1024

	reader := &countingReader{}
	opts := DefaultDecompressOptions(0)
	opts.MaxInputSize = maxInputSize

	_, err := DecompressFromReaderInto(reader, nil, opts)
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}

	if reader.n != maxInputSize+1 {
		t.Fatalf("read %d bytes, want %d", reader.n, maxInputSize+1)
	}
}

// TestDecompressFromReaderInto_OptionsRequired
// verifies that reader decoding rejects missing options.
func TestDecompressFromReaderInto_OptionsRequired(t *testing.T) {
	_, err := DecompressFromReaderInto(strings.NewReader("\x00"), nil, nil)
	if !errors.Is(err, ErrOptionsRequired) {
		t.Fatalf("expected ErrOptionsRequired, got %v", err)
	}
}

// TestDecompressN_ReturnsConsumedBytes verifies block boundaries and trailing input handling.
func TestDecompressN_ReturnsConsumedBytes(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789"), 100)

	cmp, err := Compress(data, nil)
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	decoded, nRead, err := DecompressN(cmp, DefaultDecompressOptions(len(data)))
	if err != nil {
		t.Fatalf("DecompressN failed: %v", err)
	}

	if nRead != len(cmp) {
		t.Errorf("nRead = %d, want %d (full compressed length)", nRead, len(cmp))
	}

	if !bytes.Equal(decoded, data) {
		t.Errorf("decoded mismatch")
	}

	// Back-to-back: extra bytes after the block should not be consumed
	extra := []byte("trailing")
	src := append(append([]byte(nil), cmp...), extra...)

	decoded2, nRead2, err := DecompressN(src, DefaultDecompressOptions(len(data)))
	if err != nil {
		t.Fatalf("DecompressN with trailing failed: %v", err)
	}

	if nRead2 != len(cmp) {
		t.Errorf("nRead with trailing = %d, want %d", nRead2, len(cmp))
	}

	if !bytes.Equal(decoded2, data) {
		t.Errorf("decoded with trailing mismatch")
	}

	if nRead2 < len(src) && !bytes.Equal(src[nRead2:], extra) {
		t.Errorf("advancing by nRead should leave trailing bytes unchanged")
	}
}

// TestDecompressInto_ReusesCallerBuffer verifies decoding into caller-owned memory.
func TestDecompressInto_ReusesCallerBuffer(t *testing.T) {
	data := bytes.Repeat([]byte("decode-into"), 256)

	cmp, err := Compress(data, &CompressOptions{Level: 5})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	dst := make([]byte, len(data))

	out, err := DecompressInto(cmp, dst)
	if err != nil {
		t.Fatalf("DecompressInto failed: %v", err)
	}

	if len(out) != len(data) {
		t.Fatalf("decoded length mismatch: got=%d want=%d", len(out), len(data))
	}

	if !bytes.Equal(out, data) {
		t.Fatal("decoded output mismatch")
	}

	if len(out) > 0 && &out[0] != &dst[0] {
		t.Fatal("DecompressInto should return a slice over provided destination buffer")
	}
}

// TestDecompressNInto_ReturnsConsumedBytes
// verifies the consumed length for a block with trailing data.
func TestDecompressNInto_ReturnsConsumedBytes(t *testing.T) {
	data := bytes.Repeat([]byte("concat-block"), 180)

	cmp, err := Compress(data, &CompressOptions{Level: 9})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	src := append(append([]byte(nil), cmp...), []byte("tail")...)
	dst := make([]byte, len(data))

	out, nRead, err := DecompressNInto(src, dst)
	if err != nil {
		t.Fatalf("DecompressNInto failed: %v", err)
	}

	if nRead != len(cmp) {
		t.Fatalf("nRead mismatch: got=%d want=%d", nRead, len(cmp))
	}

	if !bytes.Equal(out, data) {
		t.Fatal("decoded output mismatch")
	}
}

// TestDecompressInto_BufferTooSmall verifies the error returned for an undersized destination.
func TestDecompressInto_BufferTooSmall(t *testing.T) {
	data := bytes.Repeat([]byte("small-buffer"), 128)

	cmp, err := Compress(data, &CompressOptions{Level: 5})
	if err != nil {
		t.Fatalf("Compress failed: %v", err)
	}

	_, err = DecompressInto(cmp, make([]byte, len(data)-1))
	if !errors.Is(err, ErrOutputOverrun) {
		t.Fatalf("expected ErrOutputOverrun, got %v", err)
	}
}

// TestCopyBackRef verifies ordinary, overlapping, and invalid back-reference copies.
func TestCopyBackRef(t *testing.T) {
	t.Run("non-overlapping", func(t *testing.T) {
		dst := []byte("abcdefghXXXXXXXX")
		if err := copyBackRef(dst, 8, 8, 4); err != nil {
			t.Fatalf("copyBackRef failed: %v", err)
		}

		if got, want := string(dst), "abcdefghabcdXXXX"; got != want {
			t.Fatalf("unexpected dst: got %q want %q", got, want)
		}
	})

	t.Run("overlapping", func(t *testing.T) {
		dst := []byte{'A', 'B', 'C', 0, 0, 0, 0, 0}
		if err := copyBackRef(dst, 3, 3, 5); err != nil {
			t.Fatalf("copyBackRef failed: %v", err)
		}

		if got, want := string(dst), "ABCABCAB"; got != want {
			t.Fatalf("unexpected dst: got %q want %q", got, want)
		}
	})

	t.Run("lookbehind-underrun", func(t *testing.T) {
		dst := make([]byte, 8)
		err := copyBackRef(dst, 2, 3, 2)

		if !errors.Is(err, ErrLookBehindUnderrun) {
			t.Fatalf("expected ErrLookBehindUnderrun, got %v", err)
		}
	})

	t.Run("output-overrun", func(t *testing.T) {
		dst := make([]byte, 8)
		err := copyBackRef(dst, 7, 1, 2)

		if !errors.Is(err, ErrOutputOverrun) {
			t.Fatalf("expected ErrOutputOverrun, got %v", err)
		}
	})
}

// TestCopyBackRefMatchesBytewiseReference
// compares optimized copies with a byte-wise reference.
func TestCopyBackRefMatchesBytewiseReference(t *testing.T) {
	for outputPos := 1; outputPos <= 64; outputPos++ {
		for dist := 1; dist <= outputPos; dist++ {
			for length := 1; length <= 128; length++ {
				got := make([]byte, outputPos+length)
				for i := range got[:outputPos] {
					got[i] = byte(i*31 + 7)
				}

				want := append([]byte(nil), got...)

				for i := 0; i < length; i++ {
					want[outputPos+i] = want[outputPos-dist+i]
				}

				if err := copyBackRef(got, outputPos, dist, length); err != nil {
					t.Fatalf("outputPos=%d dist=%d length=%d: %v", outputPos, dist, length, err)
				}

				if !bytes.Equal(got, want) {
					t.Fatalf("outputPos=%d dist=%d length=%d: output mismatch", outputPos, dist, length)
				}
			}
		}
	}
}

// TestReadCompressedLE16RejectsInvalidOffsets verifies offset overflow returns an input error.
func TestReadCompressedLE16RejectsInvalidOffsets(t *testing.T) {
	for _, pos := range []int{-1, 1, math.MaxInt} {
		if _, err := readCompressedLE16([]byte{0x01, 0x02}, &pos); !errors.Is(err, ErrInputOverrun) {
			t.Errorf("position %d: expected ErrInputOverrun, got %v", pos, err)
		}
	}
}

// TestReadZeroExtendedChunksRejectsInvalidOffsets verifies invalid scan positions do not panic.
func TestReadZeroExtendedChunksRejectsInvalidOffsets(t *testing.T) {
	for _, pos := range []int{-1, math.MaxInt} {
		if _, err := readZeroExtendedChunks([]byte{0}, &pos); !errors.Is(err, ErrInputOverrun) {
			t.Errorf("position %d: expected ErrInputOverrun, got %v", pos, err)
		}
	}
}

// TestCopyLiteralRunRejectsInvalidRanges verifies overflowing source and destination ranges fail.
func TestCopyLiteralRunRejectsInvalidRanges(t *testing.T) {
	for _, tc := range []struct {
		name    string
		inPos   int
		outPos  int
		length  int
		wantErr error
	}{
		{name: "negative-input-position", inPos: -1, length: 1, wantErr: ErrInputOverrun},
		{name: "overflowing-input-range", inPos: math.MaxInt, length: 1, wantErr: ErrInputOverrun},
		{name: "negative-output-position", outPos: -1, length: 1, wantErr: ErrOutputOverrun},
		{name: "overflowing-output-range", outPos: math.MaxInt, length: 1, wantErr: ErrOutputOverrun},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inPos, outPos := tc.inPos, tc.outPos
			err := copyLiteralRun([]byte{0x41}, &inPos, make([]byte, 1), &outPos, tc.length)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

// FuzzDecompressIntoMalformedInput checks that malformed streams never panic during decoding.
func FuzzDecompressIntoMalformedInput(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{markerM4 | 1, 0, 0})
	f.Add([]byte{0x12, 0x00, 0x20, 0x00, 0xdf, 0x00, 0x00, 0x11, 0x00, 0x00})

	// Seed with real compressed streams so the fuzzer can mutate valid inputs.
	// Mutations of valid streams reach decompressor paths that random bytes miss.
	seedInputs := []struct {
		data  []byte
		level int
	}{
		{make([]byte, 4096), 1},
		{bytes.Repeat([]byte("abcdef"), 1000), 5},
		{bytes.Repeat([]byte{0xAA, 0x55}, 2048), 9},
		{[]byte("hello world, this is a test of the LZO decompressor fuzzer"), 1},
	}
	for _, s := range seedInputs {
		if compressed, err := Compress(s.data, &CompressOptions{Level: s.level}); err == nil {
			f.Add(compressed)
		}
	}

	f.Fuzz(func(_ *testing.T, src []byte) {
		if len(src) > 1<<17 {
			src = src[:1<<17]
		}

		_, _ = DecompressInto(src, make([]byte, 1<<17))
	})
}

// copyBackRef validates and expands a back-reference in dst for decoder tests.
func copyBackRef(dst []byte, outputPos, dist, length int) error {
	matchPos := outputPos - dist
	if matchPos < 0 {
		return ErrLookBehindUnderrun
	}

	if outputPos+length > len(dst) {
		return ErrOutputOverrun
	}

	copyBackRefUnchecked(dst, outputPos, matchPos, dist, length)

	return nil
}
