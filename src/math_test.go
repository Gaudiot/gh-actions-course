package src

import (
	"fmt"
	"testing"
)

func TestAdd(t *testing.T) {
	var tests = []struct {
		a, b int
		want int
	}{
		{a: 1, b: 2, want: 3},
		{a: 0, b: 92, want: 92},
		{a: 123, b: -12, want: 111},
	}

	for _, tt := range tests {
		testName := fmt.Sprintf("Sum of numbers %d and %d.", tt.a, tt.b)
		t.Run(testName, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if tt.want != got {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
