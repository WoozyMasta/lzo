// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import (
	"bytes"
	"testing"
)

// benchmarkInput stores the bytes used by a benchmark case.
type benchmarkInput struct {
	data []byte
}

// benchmarkCase selects a workload and the level used to produce its stream.
type benchmarkCase struct {
	name  string
	input benchmarkInput
	level int
}

// BenchmarkCompressInto measures representative compression workloads.
func BenchmarkCompressInto(b *testing.B) {
	inputs := benchmarkCompressionInputs()
	cases := []benchmarkCase{
		{name: "small-text-4k/level-1", input: inputs[0], level: 1},
		{name: "pattern-128k/level-1", input: inputs[1], level: 1},
		{name: "mixed-256k/level-1", input: inputs[3], level: 1},
		{name: "random-256k/level-1", input: inputs[4], level: 1},
		{name: "mixed-256k/level-5", input: inputs[3], level: 5},
		{name: "pattern-128k/level-9", input: inputs[1], level: 9},
		{name: "mixed-256k/level-9", input: inputs[3], level: 9},
		{name: "random-256k/level-9", input: inputs[4], level: 9},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			opts := &CompressOptions{Level: tc.level}
			dst := make([]byte, MaxCompressedSize(len(tc.input.data)))

			compressed, err := CompressInto(tc.input.data, dst, opts)
			if err != nil {
				b.Fatalf("setup CompressInto failed: %v", err)
			}

			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input.data)))
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				compressed, err = CompressInto(tc.input.data, dst, opts)
				if err != nil {
					b.Fatalf("CompressInto failed: %v", err)
				}
			}

			reportCompressionMetrics(b, compressed, tc.input.data)
		})
	}
}

// BenchmarkDecompressInto measures representative decoded stream shapes.
func BenchmarkDecompressInto(b *testing.B) {
	inputs := benchmarkDecompressionInputs()
	cases := []benchmarkCase{
		{name: "random-256k/from-level-1", input: inputs[4], level: 1},
		{name: "pattern-128k/from-level-1", input: inputs[1], level: 1},
		{name: "token-heavy-256k/from-level-1", input: inputs[5], level: 1},
		{name: "mixed-256k/from-level-1", input: inputs[3], level: 1},
		{name: "mixed-256k/from-level-9", input: inputs[3], level: 9},
	}

	for _, tc := range cases {
		compressed, err := Compress(tc.input.data, &CompressOptions{Level: tc.level})
		if err != nil {
			b.Fatalf("setup Compress failed for %s: %v", tc.name, err)
		}

		dst := make([]byte, len(tc.input.data))
		if _, err := DecompressInto(compressed, dst); err != nil {
			b.Fatalf("setup DecompressInto failed for %s: %v", tc.name, err)
		}

		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.input.data)))
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if _, err := DecompressInto(compressed, dst); err != nil {
					b.Fatalf("DecompressInto failed: %v", err)
				}
			}
		})
	}
}

// benchmarkRandomBytes creates deterministic incompressible benchmark input.
func benchmarkRandomBytes(size int) []byte {
	data := make([]byte, size)
	state := uint64(0x9e3779b97f4a7c15)

	for i := range data {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		data[i] = byte(state & 0xff)
	}

	return data
}

// benchmarkMixedBytes creates input with compressible and random regions.
func benchmarkMixedBytes(size int) []byte {
	data := benchmarkRandomBytes(size)
	pattern := []byte("level=info component=lzo message=benchmark payload=0123456789abcdef\n")

	for start := 0; start < len(data); start += 4096 {
		end := min(start+3072, len(data))
		for pos := start; pos < end; pos += len(pattern) {
			copy(data[pos:end], pattern)
		}
	}

	return data
}

// benchmarkTokenHeavyBytes creates data with frequent short-match candidates.
func benchmarkTokenHeavyBytes(size int) []byte {
	data := make([]byte, size)
	prefixes := benchmarkRandomBytes(64 * 4)
	random := benchmarkRandomBytes(size)

	for pos := 0; pos < len(data); pos += 8 {
		prefix := ((pos / 8) * 29 % 64) * 4
		n := min(4, len(data)-pos)
		copy(data[pos:pos+n], prefixes[prefix:prefix+n])

		if pos+n < len(data) {
			copy(data[pos+n:min(pos+8, len(data))], random[pos+n:min(pos+8, len(data))])
		}
	}

	return data
}

// benchmarkCompressionInputs returns the shared compression corpus.
func benchmarkCompressionInputs() []benchmarkInput {
	return []benchmarkInput{
		{data: bytes.Repeat([]byte("lzo benchmark text payload "), 160)},
		{data: bytes.Repeat([]byte("ABCDEF0123456789"), 8192)},
		{data: bytes.Repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 26214)},
		{data: benchmarkMixedBytes(256 << 10)},
		{data: benchmarkRandomBytes(256 << 10)},
	}
}

// benchmarkDecompressionInputs adds the token-heavy corpus to compression inputs.
func benchmarkDecompressionInputs() []benchmarkInput {
	inputs := benchmarkCompressionInputs()

	return append(inputs, benchmarkInput{
		data: benchmarkTokenHeavyBytes(256 << 10),
	})
}

// reportCompressionMetrics records output size and compression ratio.
func reportCompressionMetrics(b *testing.B, compressed, input []byte) {
	b.ReportMetric(float64(len(compressed)), "compressed-B")

	if len(input) > 0 {
		b.ReportMetric(float64(len(compressed))*100/float64(len(input)), "ratio-%")
	}
}
