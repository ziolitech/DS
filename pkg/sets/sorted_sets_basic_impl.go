package sets

import (
	"cmp"
	"slices"
)

// T cmp.Ordered - is for anything which can be compared can be int, float, string.
type SortedSet[T cmp.Ordered] struct {
	items []T
	index map[T]struct{}
}

func NewSortedSet[T cmp.Ordered]() *SortedSet[T] {
	return &SortedSet[T]{
		items: make([]T, 0),
		index: make(map[T]struct{}),
	}
}

// Add inserts an element while maintaining sorted order. Returns true if added.
func (s *SortedSet[T]) Add(val T) bool {
	if _, exists := s.index[val]; exists {
		return false
	}
	pos, _ := slices.BinarySearch(s.items, val)
	s.items = slices.Insert(s.items, pos, val)
	s.index[val] = struct{}{}
	return true
}

// Remove deletes an element. Returns true if the element existed.
func (s *SortedSet[T]) Remove(val T) bool {
	if _, exists := s.index[val]; !exists {
		return false
	}
	pos, found := slices.BinarySearch(s.items, val)
	if found {
		s.items = slices.Delete(s.items, pos, pos+1)
	}
	delete(s.index, val)
	return true
}

// Has checks membership in O(1) time.
func (s *SortedSet[T]) Has(val T) bool {
	_, exists := s.index[val]
	return exists
}

// Rank returns the 0-based index of the element, or -1 if absent.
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
		// returns the zero value of that data type.
		return zero
	}

	return s.items[0]
}

func (s *SortedSet[T]) Bottom() T {
	size := len(s.items)
	if size < 1 {
		var zero T
		// returns the zero value of that data type.
		return zero
	}

	return s.items[size-1]
}

// Range returns a copy of elements between start and end indices (inclusive).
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

func (s *SortedSet[T]) Len() int {
	return len(s.items)
}

// func main() {
// 	set := NewSortedSet[int]()
// 	set.Add(42)
// 	set.Add(10)
// 	set.Add(25)
// 	set.Add(10) // duplicate ignored

// 	fmt.Println("Range(0, 2):", set.Range(0, 2)) // [10 25 42]
// 	fmt.Println("Rank of 25:", set.Rank(25))     // 1
// 	set.Remove(25)
// 	fmt.Println("Has 25:", set.Has(25)) // false
// }

// TODO : Dig tomorrow.
