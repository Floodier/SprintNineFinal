package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	// Test normal case
	slice := generateRandomElements(10)
	if len(slice) != 10 {
		t.Errorf("Expected length 10, got %d", len(slice))
	}

	// Test zero size
	slice = generateRandomElements(0)
	if len(slice) != 0 {
		t.Errorf("Expected length 0, got %d", len(slice))
	}
}

func TestMaximum(t *testing.T) {
	// Test normal slice
	data := []int{1, 5, 3, 9, 2}
	if max := maximum(data); max != 9 {
		t.Errorf("Expected 9, got %d", max)
	}

	// Test empty slice
	if max := maximum([]int{}); max != 0 {
		t.Errorf("Expected 0, got %d", max)
	}

	// Test single element
	if max := maximum([]int{42}); max != 42 {
		t.Errorf("Expected 42, got %d", max)
	}
}

func TestMaxChunks(t *testing.T) {
	// Test normal slice
	data := []int{1, 5, 3, 9, 2, 8, 4, 7, 6, 10}
	if max := maxChunks(data); max != 10 {
		t.Errorf("Expected 10, got %d", max)
	}

	// Test empty slice
	if max := maxChunks([]int{}); max != 0 {
		t.Errorf("Expected 0, got %d", max)
	}

	// Test small slice (less than CHUNKS)
	if max := maxChunks([]int{1, 2, 3}); max != 3 {
		t.Errorf("Expected 3, got %d", max)
	}
}

func TestCompareFunctions(t *testing.T) {
	data := []int{3, 7, 2, 9, 5, 1, 8, 4, 6}
	max1 := maximum(data)
	max2 := maxChunks(data)

	if max1 != max2 {
		t.Errorf("Results don't match: maximum=%d, maxChunks=%d", max1, max2)
	}
}
