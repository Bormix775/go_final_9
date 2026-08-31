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

var globalRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = globalRand.Intn(100_000_000) + 1
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxVal := data[0]
	for _, v := range data[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	n := len(data)
	if n == 0 {
		return 0
	}

	chunkSize := n / CHUNKS
	var wg sync.WaitGroup

	localMaxes := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = n
		}

		wg.Add(1)
		go func(idx int, s, e int) {
			defer wg.Done()
			localMax := 0
			if s < e {
				localMax = data[s]
				for j := s + 1; j < e; j++ {
					if data[j] > localMax {
						localMax = data[j]
					}
				}
			}
			localMaxes[idx] = localMax
		}(i, start, end)
	}
	wg.Wait()

	globalMax := localMaxes[0]
	for _, m := range localMaxes[1:] {
		if m > globalMax {
			globalMax = m
		}
	}
	return globalMax
}

func main() {

	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
