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

// generateRandomElements возвращает случайные числа от 1 до 1 000 000.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	data := make([]int, size)

	for i := range data {
		data[i] = rand.Intn(1_000_000) + 1
	}

	return data
}

// maximum возвращает наибольший элемент или 0 для пустого слайса.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	best := data[0]

	for _, value := range data[1:] {
		if value > best {
			best = value
		}
	}

	return best
}

// maxChunks ищет максимумы частей слайса в отдельных горутинах.
func maxChunks(data []int) int {
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	maxima := make([]int, CHUNKS)

	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(index int, chunk []int) {
			defer wg.Done()

			// Каждая горутина записывает результат в свою ячейку.
			maxima[index] = maximum(chunk)
		}(i, data[start:end])
	}

	wg.Wait()

	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)

	start := time.Now()
	sequential := maximum(data)
	sequentialTime := time.Since(start).Microseconds()

	start = time.Now()
	parallel := maxChunks(data)
	parallelTime := time.Since(start).Microseconds()

	fmt.Printf("Последовательно: максимум %d, время %d мкс\n",
		sequential, sequentialTime)

	fmt.Printf("%d горутин: максимум %d, время %d мкс\n",
		CHUNKS, parallel, parallelTime)
}
