// Rostyslav Hrabenko 260ADB166
// Resources used:
// https://go.dev/tour/welcome/1 - old, trusty tour of go. Helped a lot.
// https://www.geeksforgeeks.org/go-language/goroutines-concurrency-in-golang/ - concurrency details for grade 8, anonymus routines, syncing routines
// https://pkg.go.dev/strconv - string conversions for grade 10. Which library to connect.
// https://www.geeksforgeeks.org/go-language/auto-format-go-programming-language-source-code-with-gofmt/ - how to use gofmt autoformat

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Rostyslav"
	StudentSurname = "Hrabenko"
	StudentID      = "260ADB166"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	c := 4
	// count until fits
	for c <= (n-1)/c {
		c++
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.
func SplitChunks(nums []int, k int) [][]int {
	// null check just in case
	if k <= 0 {
		return nil
	}

	// Total number of elements
	n := len(nums)

	// How many elements there are in a slice
	baseSize := n / k

	// Extra chunks get 1 additional element
	extra := n % k

	chunks := make([][]int, k)
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		// Chunk sizes differ by at most 1
		if i < extra {
			size++
		}

		// Stopping index
		end := start + size

		// Splitting chunks
		chunks[i] = nums[start:end]

		// Start new chunk where old one's ended
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	// Compare elements from both slices and append the smaller one
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	// Append remaining elements
	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)

	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	merged := []int{}
	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}
	return merged
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// https://www.geeksforgeeks.org/go-language/goroutines-concurrency-in-golang/
func SortChunks(chunks [][]int, sortFn func([]int)) {

	// Creates the counter to track how many goroutines are still running.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		// Adds 1 to the counter before starting the goroutine.
		wg.Add(1)

		// Anonymus routine
		go func(c []int) {
			defer wg.Done() // this goroutine is finished
			sortFn(c)
		}(chunk)
	}
	wg.Wait() // blocks until every Done() has happened
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}

	// Copy nums so SortChunk does not mutate the original slice
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// https://pkg.go.dev/strconv
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := []int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue // skip blank lines
		}
		// String to integer
		n, err := strconv.Atoi(trimmed)

		// Oh no, an Error!
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		nums = append(nums, n)
	}

	return nums, nil
}
