package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"nil", 0},
		{"minus", -1},
		{"big number", 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			if tt.size <= 0 {
				require.Nil(t, data)
				return
			}

			require.Len(t, data, tt.size)

			for _, v := range data {
				assert.GreaterOrEqual(t, v, 0)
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
		{"one element", []int{42}, 42},
		{"several numbers", []int{1, 5, 3, 99, 7}, 99},
		{"all equal", []int{10, 10, 10}, 10},
		{"contains zero", []int{0, 5, 2}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max := maximum(tt.data)
			require.Equal(t, tt.want, max)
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
		{"one element", []int{42}, 42},
		{"several numbers", []int{1, 5, 3, 99, 7}, 99},
		{"all equal", []int{10, 10, 10}, 10},
		{"contains zero", []int{0, 5, 2}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max := maxChunks(tt.data)
			require.Equal(t, tt.want, max)
		})
	}
}
