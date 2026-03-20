package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		panic("slise <= 0")
	}
	s := make([]int, size)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < size; i++ {
		s[i] = r.Intn(size)
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		panic("empty slice")
	}

	max := data[0]

	for _, v := range data {
		if v > max {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		panic("empty slice")
	}

	chunks := CHUNKS
	if len(data) < CHUNKS {
		chunks = len(data)
	}

	chunkSize := len(data) / chunks
	if chunkSize == 0 {
		chunkSize = 1
	}

	maxValues := make([]int, chunks)

	var wg sync.WaitGroup

	for i := 0; i < chunks; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == chunks-1 || end > len(data) {
			end = len(data)
		}

		wg.Add(1)

		go func(i, start, end int) {
			defer wg.Done()

			// защита от пустого куска
			if start >= len(data) {
				return
			}

			max := data[start]
			for j := start + 1; j < end; j++ {
				if data[j] > max {
					max = data[j]
				}
			}

			maxValues[i] = max
		}(i, start, end)
	}

	wg.Wait()

	result := maxValues[0]
	for _, v := range maxValues {
		if v > result {
			result = v
		}
	}

	return result
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()

	max := maximum(data)

	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()

	max = maxChunks(data)

	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
