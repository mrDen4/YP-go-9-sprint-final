package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements_Size(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	assert.Len(t, data, size)
}

func TestGenerateRandomElements_Range(t *testing.T) {
	size := 1000
	data := generateRandomElements(size)

	for _, v := range data {
		assert.GreaterOrEqual(t, v, 0)
		assert.Less(t, v, size)
	}
}

func TestGenerateRandomElements_Panic(t *testing.T) {
	assert.Panics(t, func() {
		generateRandomElements(0)
	})
}

func TestMaximum_Normal(t *testing.T) {
	data := []int{1, 5, 3, 9, 2}

	result := maximum(data)

	assert.Equal(t, 9, result)
}

func TestMaximum_Negative(t *testing.T) {
	data := []int{-10, -5, -3, -20}

	result := maximum(data)

	assert.Equal(t, -3, result)
}

func TestMaximum_OneElement(t *testing.T) {
	data := []int{42}

	result := maximum(data)

	assert.Equal(t, 42, result)
}

func TestMaximum_Panic(t *testing.T) {
	assert.Panics(t, func() {
		maximum([]int{})
	})
}

func TestMaxChunks_EqualsMaximum(t *testing.T) {
	data := []int{1, 5, 3, 9, 2, 8, 7, 6}

	assert.Equal(t, maximum(data), maxChunks(data))
}

func TestMaxChunks_LargeData(t *testing.T) {
	data := generateRandomElements(10000)

	assert.Equal(t, maximum(data), maxChunks(data))
}

func TestMaxChunks_SmallSlice(t *testing.T) {
	data := []int{3, 1}

	assert.Equal(t, 3, maxChunks(data))
}

func TestMaxChunks_Negative(t *testing.T) {
	data := []int{-10, -5, -3, -20}

	assert.Equal(t, -3, maxChunks(data))
}

func TestMaxChunks_Panic(t *testing.T) {
	assert.Panics(t, func() {
		maxChunks([]int{})
	})
}
