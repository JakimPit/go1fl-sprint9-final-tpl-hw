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

// generateRandomElements generates random positive elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	data := make([]int, size)

	for i := range data {
		// Положительные числа (>0)
		data[i] = r.Intn(1_000_000_000) + 1
	}

	return data
}

// maximum returns the maximum number of elements.
// For empty/nil slice returns 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in chunks (parallel).
// For empty/nil slice returns 0.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	// Слайс для максимумов по чанкам (фиксировано CHUNKS значений)
	maxes := make([]int, CHUNKS)

	// Ceil division, чтобы покрыть весь массив
	chunkSize := (len(data) + CHUNKS - 1) / CHUNKS
	if chunkSize <= 0 {
		return maximum(data)
	}

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		i := i // захват индекса
		start := i * chunkSize
		end := start + chunkSize
		if start > len(data) {
			start = len(data)
		}
		if end > len(data) {
			end = len(data)
		}

		go func(slice []int) {
			defer wg.Done()
			maxes[i] = maximum(slice) // slice может быть пустым -> 0
		}(data[start:end])
	}

	wg.Wait()
	return maximum(maxes)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed)
}
