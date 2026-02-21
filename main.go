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

	slice := make([]int, size)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := range size {
		slice[i] = rng.Intn(size)
	}

	return slice
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {

	if len(data) == 0 {
		return 0
	}

	max := data[0]

	for _, val := range data {
		if val > max {
			max = val
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {

	if len(data) == 0 {
		return 0
	}
	var wg sync.WaitGroup

	maxSlice := make([]int, CHUNKS)

	chunkSize := (len(data) + CHUNKS - 1) / CHUNKS

	for i := range CHUNKS {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if start >= len(data) {
			maxSlice[i] = data[0]
			continue
		}
		wg.Add(1)
		go func(index int, chunk []int) {
			defer wg.Done()

			maxVal := chunk[0]
			for _, val := range chunk {
				if val > maxVal {
					maxVal = val
				}
			}
			maxSlice[index] = maxVal
		}(i, data[start:end])
	}
	wg.Wait()

	result := maxSlice[0]

	for i := 1; i < CHUNKS; i++ {
		if maxSlice[i] > result {
			result = maxSlice[i]
		}
	}
	return result

}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	randomInts := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	timer := time.Now()
	max := maximum(randomInts)
	elapsed := time.Since(timer)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	timer = time.Now()
	max = maxChunks(randomInts)
	elapsed = time.Since(timer)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())
}
