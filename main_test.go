package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	test := generateRandomElements(0)
	require.Nil(t, test)

	test = generateRandomElements(10)
	require.Len(t, test, 10)

	for _, v := range test {
		assert.Greater(t, v, 0)
	}
}

func TestMaximum(t *testing.T) {
	require.Equal(t, 0, maximum(nil))
	require.Equal(t, 0, maximum([]int{}))
	require.Equal(t, 42, maximum([]int{42}))

	arr := []int{1, 5, 3, 99, 7}
	require.Equal(t, 99, maximum(arr))

	arr = []int{10, 10, 10}
	require.Equal(t, 10, maximum(arr))

}

func TestMaxChunks(t *testing.T) {
	require.Equal(t, 0, maxChunks(nil))

	arr := []int{1, 10, 3, 7}
	require.Equal(t, 10, maxChunks(arr))

	arr = []int{5, 1000, 22, 7, 1, 999}
	require.Equal(t, 1000, maxChunks(arr))
}
