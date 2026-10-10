# lzo

[lzo] is a pure Go implementation of LZO1X block compression and decompression.
It gives Go applications an interoperable LZO1X stream format
without a cgo or native-library runtime dependency.

The project aims to provide predictable decoding for untrusted input,
caller-controlled memory use,
and a small API for applications that need to read or produce LZO1X data.
It handles the compressed block; archive and container framing
remain the responsibility of the calling application.

## When to use it

Use `lzo` when a Go program needs to read or write LZO1X blocks
used by an archive, game asset, or another binary format.
It is useful when deployments need a self-contained Go implementation
and when callers need control over output buffers or decompression limits.

## Installation

```sh
go get github.com/woozymasta/lzo
```

## Basic use

Compress with the default fast level,
then decode with the expected output size:

```go
package main

import (
    "fmt"
    "log"

    "github.com/woozymasta/lzo"
)

func main() {
    input := []byte("LZO1X data")
    compressed, err := lzo.Compress(input, nil)
    if err != nil {
        log.Fatal(err)
    }

    decoded, err := lzo.Decompress(
        compressed,
        lzo.DefaultDecompressOptions(len(input)),
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(string(decoded))
}
```

## What it provides

* Fast LZO1X-1 compression at levels 0–1
  and higher-ratio LZO1X-999 compression at levels 2–9.
* Bound-checked decoding with an explicit output size.
  Reader APIs can cap the amount of compressed input they read.
* Caller-owned input and output buffers for allocation-sensitive paths,
  plus reusable encoder state for repeated high-compression calls.
* Standard LZO1X streams with interoperability tests against `liblzo2`.
* A pure Go implementation
  with no runtime dependencies outside the standard library.

The encoder implementation is based in part
on the permissively licensed [AxioDL/lzokay] project.

[lzo]: https://pkg.go.dev/github.com/woozymasta/lzo
[AxioDL/lzokay]: https://github.com/AxioDL/lzokay
