package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size=0", func(t *testing.T) {
		data := generateRandomElements(0)
		if len(data) != 0 {
			t.Fatalf("expected len=0, got %d", len(data))
		}
	})

	t.Run("size<0", func(t *testing.T) {
		data := generateRandomElements(-10)
		if len(data) != 0 {
			t.Fatalf("expected len=0, got %d", len(data))
		}
	})

	t.Run("size>0", func(t *testing.T) {
		n := 1000
		data := generateRandomElements(n)
		if len(data) != n {
			t.Fatalf("expected len=%d, got %d", n, len(data))
		}
		for i, v := range data {
			if v <= 0 {
				t.Fatalf("expected positive int at index %d, got %d", i, v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("nil slice", func(t *testing.T) {
		var data []int
		if got := maximum(data); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		data := []int{}
		if got := maximum(data); got != 0 {
			t.Fatalf("expected 0, got %d", got)
		}
	})

	t.Run("one element", func(t *testing.T) {
		data := []int{42}
		if got := maximum(data); got != 42 {
			t.Fatalf("expected 42, got %d", got)
		}
	})

	t.Run("many elements", func(t *testing.T) {
		data := []int{1, 10, 3, 7, 10, 2}
		if got := maximum(data); got != 10 {
			t.Fatalf("expected 10, got %d", got)
		}
	})
}

func TestMaxChunksEqualsMaximum(t *testing.T) {
	cases := []struct {
		name string
		data []int
	}{
		{"empty", []int{}},
		{"one", []int{5}},
		{"small", []int{3, 1, 9, 2, 9, 7}},
		{"len<chunks", []int{2, 8, 1}}, // меньше 8 элементов
		{"len=chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"len>chunks", []int{5, 1, 12, 3, 9, 2, 4, 7, 8, 11}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := maximum(tc.data)
			got := maxChunks(tc.data)
			if got != want {
				t.Fatalf("expected %d, got %d", want, got)
			}
		})
	}
}
