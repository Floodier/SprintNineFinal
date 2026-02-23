package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Normal case", 10, 10},
		{"Zero size", 0, 0},
		{"Negative size", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slice := generateRandomElements(tt.size)
			assert.Len(t, slice, tt.expected, "Slice length should be %d", tt.expected)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Normal slice", []int{1, 5, 3, 9, 2}, 9},
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Negative numbers", []int{-5, -2, -10, -3}, -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			assert.Equal(t, tt.expected, result, "maximum() returned wrong value")
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Normal slice", []int{1, 5, 3, 9, 2, 8, 4, 7, 6, 10}, 10},
		{"Empty slice", []int{}, 0},
		{"Small slice", []int{1, 2, 3}, 3},
		{"Negative numbers", []int{-5, -2, -10, -3, -1}, -1},
		{"Single element", []int{42}, 42},
		{"All equal", []int{7, 7, 7, 7, 7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			assert.Equal(t, tt.expected, result, "maxChunks() returned wrong value")
		})
	}
}

func TestCompareFunctions(t *testing.T) {
	tests := []struct {
		name string
		data []int
	}{
		{"Normal slice", []int{3, 7, 2, 9, 5, 1, 8, 4, 6}},
		{"Small slice", []int{1, 2, 3}},
		{"Single element", []int{42}},
		{"Negative numbers", []int{-5, -2, -10, -3}},
		{"All equal", []int{7, 7, 7, 7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			max1 := maximum(tt.data)
			max2 := maxChunks(tt.data)
			assert.Equal(t, max1, max2, "maximum() and maxChunks() should match for %v", tt.data)
		})
	}
}
