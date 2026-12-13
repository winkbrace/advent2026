package day01_test

import (
	"os"
	"testing"

	"github.com/winkbrace/advent2026/day01"
)

// small has four distinct numbers with distinct counts:
// 5 appears 4 times, 3 appears 3 times, 2 appears 2 times, 7 appears once.
const small = `5
5
5
5
3
3
3
2
2
7`

func TestA(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "example", input: readExample(t), want: 57 * 43 * 76},
		{name: "small", input: small, want: 5 * 3 * 2},
		{name: "trailing newline", input: small + "\n", want: 5 * 3 * 2},
		{name: "invalid line", input: "5\nabc\n3", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := day01.A(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got no error, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("got unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestB(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "example", input: readExample(t), want: 55 * 45 * 78},
		{name: "small", input: small, want: 7 * 2 * 3},
		{name: "invalid line", input: "5\nabc\n3", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := day01.B(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got no error, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("got unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// readExample returns the contents of example.txt. Tests run with the
// package folder as working directory, so the relative path works.
func readExample(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile("example.txt")
	if err != nil {
		t.Fatalf("reading example input: %v", err)
	}
	return string(content)
}
