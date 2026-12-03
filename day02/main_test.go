package main

import "testing"

func TestSolve(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tc := range tests {
		got := solve(tc.input)
		if got != tc.want {
			t.Errorf("solve(%q) = %d; want %d", tc.input, got, tc.want)
		}
	}
}
