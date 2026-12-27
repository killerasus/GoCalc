package stack

type IStack[T any] interface {
	Push(T)
	Pop() (T, bool)
	Peek() (T, bool)
	Peeki(i int) (T, bool)
	Size() int
	IsEmpty() bool
}

type Stack[T any] struct {
	stack []T
}

func (s *Stack[T]) Push(v T) {
	s.stack = append(s.stack, v)
}

func (s *Stack[T]) Peek() (T, bool) {
	return s.Peeki(0)
}

func (s *Stack[T]) Peeki(i int) (T, bool) {
	if i < 0 || i >= len(s.stack) {
		var zero T
		return zero, false
	}
	return s.stack[len(s.stack)-1-i], true
}

func (s *Stack[T]) Pop() (T, bool) {
	value, ok := s.Peek()
	if ok {
		last := len(s.stack) - 1
		// Release references held in the unused part of the backing slice.
		var zero T
		s.stack[last] = zero
		s.stack = s.stack[:last]
	}
	return value, ok
}

func (s *Stack[T]) Size() int {
	return len(s.stack)
}

func (s *Stack[T]) IsEmpty() bool {
	return len(s.stack) == 0
}
