package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"negative size", -10, 0},
		{"zero size", 0, 0},
		{"single element", 1, 1},
		{"multiple elements", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			require.Len(t, data, tt.wantLen)

			for i, value := range data {
				require.Greater(t, value, 0, "element at index %d", i)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{12}, 12},
		{"maximum at start", []int{10, 3, 5, 2}, 10},
		{"maximum in middle", []int{2, 4, 9, 3}, 9},
		{"maximum at end", []int{1, 3, 5, 8}, 8},
		{"equal elements", []int{6, 6, 6}, 6},
		{"negative elements", []int{-7, -2, -5}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			require.Equal(t, tt.want, result)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"single element", []int{15}, 15},
		{"small slice", []int{3, 8, 2}, 8},
		{"eight elements", []int{1, 2, 9, 4, 5, 6, 7, 8}, 9},
		{"equal chunks", []int{1, 2, 3, 4, 5, 6, 7, 8, 50, 10, 11, 12, 13, 14, 15, 16}, 50},
		{"remaining elements", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 30}, 30},
		{"equal elements", []int{4, 4, 4, 4, 4, 4, 4, 4}, 4},
		{"negative elements", []int{-8, -3, -6, -1, -5, -7, -2, -4}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			require.Equal(t, tt.want, result)
		})
	}
}
