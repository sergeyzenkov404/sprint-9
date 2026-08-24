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
		return nil
	}
	s := make([]int, size)
	src := rand.NewSource(228)
	for i := 0; i < size; i++ {
		random := src.Int63()
		s[i] = int(random)
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, m := range data {
		if m > max {
			max = m
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	maxCh := make([]int, CHUNKS)
	var wg sync.WaitGroup
	size := len(data) / CHUNKS

	for i := 0; i < 7; i++ {
		smallData := data[i*size : i*size+size]
		wg.Add(1)
		go func() {
			maxCh[i] = maximum(smallData)
			wg.Done()
		}()
		wg.Wait()
	}

	maxMax := maximum(maxCh)
	return maxMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	slice := generateRandomElements(SIZE)
	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	tN := time.Now()
	max := maximum(slice)
	elapsed := time.Since(tN).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	tN = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(tN).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
