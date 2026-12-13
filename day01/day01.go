package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// A Multiply the 3 most common numbers
func A(input string) (int, error) {
	// counted: nr => count
	counted := map[int]int{}
	for line := range strings.Lines(input) {
		nr, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return 0, fmt.Errorf("invalid input line: %w", err)
		}
		counted[nr]++
	}

	// sort
	numbers := slices.Collect(maps.Keys(counted))
	slices.SortFunc(numbers, func(a, b int) int {
		return cmp.Compare(counted[b], counted[a]) // sort desc
	})

	// multiply
	result := numbers[0] * numbers[1] * numbers[2]

	return result, nil
}

func B(input string) (int, error) {
	return 12, nil
}
