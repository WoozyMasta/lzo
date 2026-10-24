// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

/*
Package lzo provides pure Go LZO1X block compression and decompression.

[Compress] supports fast LZO1X-1
and higher-ratio LZO1X-999 levels through [CompressOptions].
The decoder validates input and output bounds;
reader APIs can limit compressed input with [DecompressOptions].

Use [CompressInto] and [DecompressInto] to reuse caller-owned buffers,
or [Encoder] to retain LZO1X-999 state between calls.
The package produces standard LZO1X streams compatible with liblzo2.
*/
package lzo
