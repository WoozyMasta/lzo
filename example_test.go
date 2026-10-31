// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo_test

import (
	"bytes"
	"fmt"

	"github.com/woozymasta/lzo"
)

// ExampleCompress demonstrates compressing and decoding an LZO1X block.
func ExampleCompress() {
	input := []byte("LZO1X data")

	compressed, err := lzo.Compress(input, nil)
	if err != nil {
		panic(err)
	}

	decoded, err := lzo.Decompress(
		compressed,
		lzo.DefaultDecompressOptions(len(input)),
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(decoded))

	// Output: LZO1X data
}

// ExampleCompressInto demonstrates compression and decompression with caller-owned buffers.
func ExampleCompressInto() {
	input := []byte("caller-owned buffers")
	compressedBuffer := make([]byte, lzo.MaxCompressedSize(len(input)))

	compressed, err := lzo.CompressInto(input, compressedBuffer, nil)
	if err != nil {
		panic(err)
	}

	decodedBuffer := make([]byte, len(input))

	decoded, err := lzo.DecompressInto(compressed, decodedBuffer)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(decoded))

	// Output: caller-owned buffers
}

// ExampleDecompressN demonstrates decoding concatenated blocks using the consumed byte count.
func ExampleDecompressN() {
	firstInput := []byte("first block")
	secondInput := []byte("second block")

	first, err := lzo.Compress(firstInput, nil)
	if err != nil {
		panic(err)
	}

	second, err := lzo.Compress(secondInput, nil)
	if err != nil {
		panic(err)
	}

	stream := append(append([]byte(nil), first...), second...)

	firstOutput, nRead, err := lzo.DecompressN(
		stream,
		lzo.DefaultDecompressOptions(len(firstInput)),
	)
	if err != nil {
		panic(err)
	}

	secondOutput, _, err := lzo.DecompressN(
		stream[nRead:],
		lzo.DefaultDecompressOptions(len(secondInput)),
	)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(firstOutput))
	fmt.Println(string(secondOutput))

	// Output:
	// first block
	// second block
}

// ExampleDecompressFromReader demonstrates decoding reader input with a size limit.
func ExampleDecompressFromReader() {
	input := []byte("bounded reader input")

	compressed, err := lzo.Compress(input, nil)
	if err != nil {
		panic(err)
	}

	opts := lzo.DefaultDecompressOptions(len(input))
	opts.MaxInputSize = len(compressed)

	decoded, err := lzo.DecompressFromReader(bytes.NewReader(compressed), opts)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(decoded))

	// Output: bounded reader input
}

// ExampleEncoder_CompressInto demonstrates reusing an encoder and destination buffer.
func ExampleEncoder_CompressInto() {
	encoder := lzo.NewEncoder()
	inputs := [][]byte{[]byte("first record"), []byte("second record")}
	buffer := make([]byte, lzo.MaxCompressedSize(len(inputs[1])))
	opts := &lzo.CompressOptions{Level: 9}

	for _, input := range inputs {
		compressed, err := encoder.CompressInto(input, buffer, opts)
		if err != nil {
			panic(err)
		}

		decoded, err := lzo.Decompress(
			compressed,
			lzo.DefaultDecompressOptions(len(input)),
		)
		if err != nil {
			panic(err)
		}

		fmt.Println(string(decoded))
	}

	// Output:
	// first record
	// second record
}
