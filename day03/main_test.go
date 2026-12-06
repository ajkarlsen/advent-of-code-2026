package main

import "testing"

func TestSolvePart1(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{
			input: `
.#..#
.....
.....
.#..#
.....
`,
			want: 1,
		},
		{
			input: `
.....
.....
.##..
.##..
.....
`,
			want: 1,
		},
		{
			input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
			want: 1,
		},
		{
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`,
			want: 2,
		},
		{
			input: `
#####
#####
#####
#####
#####
`,
			want: 30,
		},
	}
	for _, tc := range tests {
		t.Run("test", func(t *testing.T) {
			got := solvePart1(tc.input)
			if got != tc.want {
				t.Errorf("solve(%s) = %d; want %d", tc.input, got, tc.want)
			}
		})
	}
}
