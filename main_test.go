package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	/*	sl := sgenerateRandomElements(-3232)
		assert.Equal(t, sl, nil)
		sl = generateRandomElements(0)
		assert.Equal(t, sl, nil)
		sl=generateRandomElements(1)
		assert.Equal(t, sl, 1)
		sl = generateRandomElements(22)
		assert.Equal(t, sl, 22)
		sl = generateRandomElements(231324)
		assert.Equal(t, sl, 231324)	*/
	sizeC := []struct {
		size int
		res  int
	}{
		{-12, 0},
		{-1, 0},
		{0, 0},
		{1, 1},
		{3, 3},
		{32323, 32323},
		{52343, 52343},
		{444444444, 444444444},
	}
	for _, s := range sizeC {
		assert.Equal(t, s.res, len(generateRandomElements(s.size)))
	}

}

func TestMaximum(t *testing.T) {
	maxV := []struct {
		slice []int
		res   int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{0}, 0},
		{[]int{-5, 0, 3}, 3},
		{[]int{0, -5, 3}, 3},
		{[]int{3, 0, -5}, 3},
		{[]int{3, 44, 444}, 444},
	}
	for _, m := range maxV {
		assert.Equal(t, m.res, maximum(m.slice))
	}
}
