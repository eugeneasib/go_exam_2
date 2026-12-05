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
		return []int{}
	}

	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = rand.Intn(1_000_000) + 1
	}

	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	largest := data[0]
	for _, number := range data[1:] {
		if number > largest {
			largest = number
		}
	}

	return largest
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	results := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(index int, part []int) {
			defer wg.Done()
			results[index] = maximum(part)
		}(i, data[start:end])
	}

	wg.Wait()
	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	numbers := generateRandomElements(SIZE)

	fmt.Println("Последовательный поиск")
	start := time.Now()
	result := maximum(numbers)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимум: %d\nВремя: %d мкс\n", result, elapsed)

	fmt.Printf("Поиск с помощью %d горутин\n", CHUNKS)
	start = time.Now()
	result = maxChunks(numbers)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимум: %d\nВремя: %d мкс\n", result, elapsed)
}
