// Rostyslav Hrabenko 260ADB166
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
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

	n := len(nums)
	baseSize := n / k
	extra := n % k // The first 'extra' chunks get 1 additional element

	chunks := make([][]int, k)
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end]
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
	len_chunks := len(chunks)

	if len_chunks == 0 {
		return []int{}
	}
	
	merged := make([]int, len_chunks)

	// Merge slices one by one
	for _, chunk := range chunks {
		merged = MergeTwo(merged, chunk)
	}

	return merged
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// https://www.geeksforgeeks.org/go-language/goroutines-concurrency-in-golang/
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // one more goroutine to wait for (before starting it!)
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
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
