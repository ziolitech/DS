package sets

import (
	"slices"
)

type OrderedSet[T comparable] struct {
	items []T
	index map[T]int
}

func NewOrderedSet[T comparable]() *OrderedSet[T] {
	return &OrderedSet[T]{
		items: make([]T, 0),
		index: make(map[T]int),
	}
}

// Add inserts an item at the end if it does not already exist.
func (s *OrderedSet[T]) Add(val T) {
	if _, exists := s.index[val]; exists {
		return
	}
	s.index[val] = len(s.items)
	s.items = append(s.items, val)
}

// Remove deletes an item and shifts subsequent elements to preserve order.
func (s *OrderedSet[T]) Remove(val T) {
	idx, exists := s.index[val]
	if !exists {
		return
	}
	delete(s.index, val)
	s.items = slices.Delete(s.items, idx, idx+1)

	// Update indices for shifted elements
	for i := idx; i < len(s.items); i++ {
		s.index[s.items[i]] = i
	}
}

// Contains checks membership in O(1) time.
func (s *OrderedSet[T]) Contains(val T) bool {
	_, exists := s.index[val]
	return exists
}

// Values returns a copy of the items in insertion order.
func (s *OrderedSet[T]) Values() []T {
	return slices.Clone(s.items)
}

func (s *OrderedSet[T]) Len() int {
	return len(s.items)
}

func (s *OrderedSet[T]) Top() T {
	if len(s.items) < 1 {
		var zero T
		// returns the zero value of that data type.
		return zero
	}

	return s.items[0]
}

func (s *OrderedSet[T]) Bottom() T {
	size := len(s.items)
	if size < 1 {
		var zero T
		// returns the zero value of that data type.
		return zero
	}

	return s.items[size-1]
}

// func main() {
// 	set := NewOrderedSet[string]()
// 	set.Add("first")
// 	set.Add("second")
// 	set.Add("third")
// 	set.Add("first") // Ignored (duplicate)

// 	set.Remove("second") // Order becomes: first, third
// 	set.Add("fourth")    // Order becomes: first, third, fourth

// 	fmt.Println(set.Values()) // Output: [first third fourth]
// }
