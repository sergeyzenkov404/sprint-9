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
	s := make([]int, size)
	for i := 0; i < size; i++ {
		s[i] = rand.Int()
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	maxim := data[0]
	for _, m := range data {
		if m > maxim {
			maxim = m
		}
	}
	return maxim
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	maxCh := make([]int, CHUNKS)
	var wg sync.WaitGroup
	size := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		s := i * size
		e := i*size + size
		if i == CHUNKS-1 {
			e += len(data) % CHUNKS
		}
		smallData := data[s:e]
		wg.Add(1)
		go func() {
			maxCh[i] = maximum(smallData)
			defer wg.Done()
		}()
	}
	wg.Wait()
	return maximum(maxCh)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	slice := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	tN := time.Now()
	max := maximum(slice)
	elapsed := time.Since(tN).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	tN = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(tN).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
