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
	if size <= 0 {
		return nil
	}
	arr := make([]int, size)
	for i := 0; i < size; i++ {
		arr[i] = rand.Int() // тк по усл только положительные
	}
	return arr
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, x := range data {
		if x > max {
			max = x
		}
	}
	return max
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	chunk := len(data) / CHUNKS
	maxChunks := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunk
		end := start + chunk
		if i == CHUNKS-1 {
			end = len(data)
		}
		go func(part []int, k int) {
			defer wg.Done()
			// последний кусок забирает остаток
			maxChunks[k] = maximum(part)
		}(data[start:end], i)
	}

	wg.Wait()
	return maximum(maxChunks)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	arr := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(arr)
	elapsed := time.Now().Sub(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(arr)
	elapsed = time.Now().Sub(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())
}
