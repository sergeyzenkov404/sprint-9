package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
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
		//	assert.Equal(t, s.res, len(generateRandomElements(s.size)))
		assert.Len(t, generateRandomElements(s.size), s.res)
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
