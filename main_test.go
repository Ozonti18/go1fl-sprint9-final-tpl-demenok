package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"negative size", -1, 0},
		{"zero size", 0, 0},
		{"one element", 1, 1},
		{"many elements", 1000, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)

			if len(data) != tt.want {
				t.Fatalf("длина %d, ожидалось %d",
					len(data), tt.want)
			}

			for i, value := range data {
				if value < 1 || value > 1_000_000 {
					t.Fatalf("data[%d] = %d вне диапазона",
						i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	checkMaximum(t, maximum)
}

func TestMaxChunks(t *testing.T) {
	checkMaximum(t, maxChunks)
}

func checkMaximum(t *testing.T, search func([]int) int) {
	t.Helper()

	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"short", []int{2, 9, 1}, 9},
		{"equal", []int{5, 5, 5, 5, 5, 5, 5, 5}, 5},
		{"first", []int{12, 2, 3, 4, 5, 6, 7, 8}, 12},
		{"middle", []int{1, 2, 3, 15, 5, 6, 7, 8}, 15},
		{"last", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"repeated", []int{1, 9, 3, 4, 9, 6, 7, 8}, 9},
		{"negative", []int{-8, -3, -6, -7, -2, -9, -5, -4}, -2},
		{"remainder", []int{1, 2, 3, 4, 5, 6, 7, 8, 99}, 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := search(tt.data); got != tt.want {
				t.Errorf("получено %d, ожидалось %d",
					got, tt.want)
			}
		})
	}
}

func TestMaxChunksBoundaries(t *testing.T) {
	for size := 1; size <= 4*CHUNKS; size++ {
		data := make([]int, size)

		for i := range data {
			data[i] = 1

			if got := maxChunks(data); got != 1 {
				t.Fatalf("длина %d, индекс %d: получено %d",
					size, i, got)
			}

			data[i] = 0
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	data := generateRandomElements(10_000_000)

	b.Run("maximum", func(b *testing.B) {
		for b.Loop() {
			maximum(data)
		}
	})

	b.Run("maxChunks", func(b *testing.B) {
		for b.Loop() {
			maxChunks(data)
		}
	})
}
