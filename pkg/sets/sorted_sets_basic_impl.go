package sets

import (
	"cmp"
	"slices"
)

// SortedSet tracks sorted unique elements alongside their occurrence counts (Sorted Multiset).
type SortedSet[T cmp.Ordered] struct {
	items []T
	freq  map[T]int
	total int
}

func NewSortedSet[T cmp.Ordered]() *SortedSet[T] {
	return &SortedSet[T]{
		items: make([]T, 0),
		freq:  make(map[T]int),
	}
}

// Add inserts an element or increments its frequency.
// Returns the new frequency of the element.
func (s *SortedSet[T]) Add(val T) int {
	s.total++
	if count, exists := s.freq[val]; exists {
		s.freq[val] = count + 1
		return count + 1
	}

	pos, _ := slices.BinarySearch(s.items, val)
	s.items = slices.Insert(s.items, pos, val)
	s.freq[val] = 1
	return 1
}

// Remove decrements an element's frequency, deleting it from the sorted slice
// only when its count reaches 0. Returns true if the element existed.
func (s *SortedSet[T]) Remove(val T) bool {
	count, exists := s.freq[val]
	if !exists {
		return false
	}

	s.total--
	if count > 1 {
		s.freq[val] = count - 1
		return true
	}

	pos, found := slices.BinarySearch(s.items, val)
	if found {
		s.items = slices.Delete(s.items, pos, pos+1)
	}
	delete(s.freq, val)
	return true
}

// RemoveAll deletes all occurrences of val regardless of frequency.
// Returns the number of occurrences removed.
func (s *SortedSet[T]) RemoveAll(val T) int {
	count, exists := s.freq[val]
	if !exists {
		return 0
	}

	pos, found := slices.BinarySearch(s.items, val)
	if found {
		s.items = slices.Delete(s.items, pos, pos+1)
	}
	delete(s.freq, val)
	s.total -= count
	return count
}

// Count returns the frequency of val (0 if absent) in O(1) time.
func (s *SortedSet[T]) Count(val T) int {
	return s.freq[val]
}

// Has checks membership in O(1) time.
func (s *SortedSet[T]) Has(val T) bool {
	return s.freq[val] > 0
}

// Rank returns the 0-based index of the unique element, or -1 if absent.
func (s *SortedSet[T]) Rank(val T) int {
	if !s.Has(val) {
		return -1
	}
	pos, _ := slices.BinarySearch(s.items, val)
	return pos
}

func (s *SortedSet[T]) Top() T {
	if len(s.items) < 1 {
		var zero T
		return zero
	}
	return s.items[0]
}

func (s *SortedSet[T]) Bottom() T {
	size := len(s.items)
	if size < 1 {
		var zero T
		return zero
	}
	return s.items[size-1]
}

// Range returns a copy of unique elements between start and end indices (inclusive).
func (s *SortedSet[T]) Range(start, end int) []T {
	if start < 0 {
		start = 0
	}
	if end >= len(s.items) {
		end = len(s.items) - 1
	}
	if start > end || len(s.items) == 0 {
		return nil
	}
	res := make([]T, end-start+1)
	copy(res, s.items[start:end+1])
	return res
}

// Len returns the number of unique elements.
func (s *SortedSet[T]) Len() int {
	return len(s.items)
}

// TotalLen returns the total count of all elements including duplicates.
func (s *SortedSet[T]) TotalLen() int {
	return s.total
}
