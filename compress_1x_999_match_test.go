// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lzo

package lzo

import "testing"

// TestFindBetterMatch checks distance classes against the selected shorter match.
func TestFindBetterMatch(t *testing.T) {
	tests := []struct {
		name         string
		matchLen     int
		matchOff     int
		bestOffsets  map[int]int
		wantMatchLen int
		wantMatchOff int
	}{
		{
			name:     "m4 to m2 uses shorter offset",
			matchLen: maxLenM2 + 2,
			matchOff: maxOffsetM3 + 1,
			bestOffsets: map[int]int{
				maxLenM2:     maxOffsetM2,
				maxLenM2 + 2: maxOffsetM2 + 1,
			},
			wantMatchLen: maxLenM2,
			wantMatchOff: maxOffsetM2,
		},
		{
			name:     "m4 to m2 rejects far shorter offset",
			matchLen: maxLenM2 + 2,
			matchOff: maxOffsetM3 + 1,
			bestOffsets: map[int]int{
				maxLenM2:     maxOffsetM2 + 1,
				maxLenM2 + 2: maxOffsetM2,
			},
			wantMatchLen: maxLenM2 + 2,
			wantMatchOff: maxOffsetM3 + 1,
		},
		{
			name:     "m4 to m3 uses shorter offset",
			matchLen: maxLenM4 + 2,
			matchOff: maxOffsetM3 + 1,
			bestOffsets: map[int]int{
				maxLenM4:     maxOffsetM3 + 1,
				maxLenM4 + 1: maxOffsetM3,
			},
			wantMatchLen: maxLenM4 + 1,
			wantMatchOff: maxOffsetM3,
		},
		{
			name:     "m4 to m3 rejects far shorter offset",
			matchLen: maxLenM4 + 2,
			matchOff: maxOffsetM3 + 1,
			bestOffsets: map[int]int{
				maxLenM4:     maxOffsetM3,
				maxLenM4 + 1: maxOffsetM3 + 1,
			},
			wantMatchLen: maxLenM4 + 2,
			wantMatchOff: maxOffsetM3 + 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bestOffsets := make([]int, maxLenM3+2)
			for matchLen, matchOff := range tt.bestOffsets {
				bestOffsets[matchLen] = matchOff
			}

			matchLen := tt.matchLen
			matchOff := tt.matchOff
			findBetterMatch(bestOffsets, &matchLen, &matchOff)

			if matchLen != tt.wantMatchLen || matchOff != tt.wantMatchOff {
				t.Fatalf("findBetterMatch() = (%d, %d), want (%d, %d)",
					matchLen, matchOff, tt.wantMatchLen, tt.wantMatchOff)
			}
		})
	}
}
