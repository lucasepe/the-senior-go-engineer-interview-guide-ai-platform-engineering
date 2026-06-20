// Package chunk splits text into stable, overlapping word windows.
package chunk

import (
	"errors"
	"strings"
)

// Words returns chunks of size words with overlap shared between neighbors.
func Words(text string, size, overlap int) ([]string, error) {
	if size <= 0 {
		return nil, errors.New("size must be positive")
	}
	if overlap < 0 || overlap >= size {
		return nil, errors.New("overlap must be non-negative and below size")
	}

	words := strings.Fields(text)
	var result []string
	for start := 0; start < len(words); start += size - overlap {
		end := min(start+size, len(words))
		result = append(result, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return result, nil
}
