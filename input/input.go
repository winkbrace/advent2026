package input

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func Read(puzzle string, filename string) (string, error) {
	path := filepath.Join(getDir(puzzle), filename)
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("unreadable input file: %w", err)
	}

	return strings.TrimSpace(string(content)), nil
}

// Build the dir string from the puzzle number "1a" -> "day01a"
func getDir(puzzle string) string {
	length := len(puzzle)
	nr, err := strconv.Atoi(puzzle[:(length - 1)])
	if err != nil {
		fmt.Fprintln(os.Stderr, "not a valid day number: ", err)
		os.Exit(1)
	}
	// part := puzzle[(length - 1):]

	return fmt.Sprintf("day%02d", nr)
}
