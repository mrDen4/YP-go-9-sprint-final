package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"normal", 10},
		{"size_1", 1},
		{"size_0", 0},
		{"negative", -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if tt.size <= 0 {
				// проверяем, что при size <= 0 возвращается nil
				assert.Nil(t, result)
			} else {
				// проверяем, что слайс нужного размера
				assert.Len(t, result, tt.size)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	t.Run("empty_slice", func(t *testing.T) {
		assert.Equal(t, 0, maximum(nil))
	})

	t.Run("normal_slice", func(t *testing.T) {
		data := []int{1, 5, 3}
		assert.Equal(t, 5, maximum(data))
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("empty_slice", func(t *testing.T) {
		assert.Equal(t, 0, maxChunks(nil))
	})

	t.Run("normal_slice", func(t *testing.T) {
		data := []int{1, 9, 3, 7}
		assert.Equal(t, 9, maxChunks(data))
	})
}
