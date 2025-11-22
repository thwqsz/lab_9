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
	if size == 0 {
		return nil
	}
	arr := make([]int, size)
	for i := 0; i < size; i++ {
		arr[i] = rand.Int() + 1 // тк по усл только положительные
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

	var wg sync.WaitGroup
	chunk := len(data) / CHUNKS
	maxChunks := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()

			start := k * chunk
			end := start + chunk

			// последний кусок забирает остаток
			if k == CHUNKS-1 {
				end = len(data)
			}

			localMax := data[start]
			for j := start; j < end; j++ {
				if data[j] > localMax {
					localMax = data[j]
				}
			}

			maxChunks[k] = localMax
		}(i)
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
