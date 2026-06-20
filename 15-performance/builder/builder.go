// Package builder contains equivalent text-building implementations for
// benchmarking allocation behavior.
package builder

import (
	"strconv"
	"strings"
)

// BuildNaive constructs a comma-separated sequence using repeated concatenation.
func BuildNaive(count int) string {
	result := ""
	for i := 0; i < count; i++ {
		if i > 0 {
			result += ","
		}
		result += strconv.Itoa(i)
	}
	return result
}

// BuildBuffered constructs the same sequence with a strings.Builder.
func BuildBuffered(count int) string {
	var result strings.Builder
	for i := 0; i < count; i++ {
		if i > 0 {
			result.WriteByte(',')
		}
		result.WriteString(strconv.Itoa(i))
	}
	return result.String()
}
