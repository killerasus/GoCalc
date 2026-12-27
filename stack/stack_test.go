package stack_test

import (
	"calculator/stack"
	"testing"
)

func TestStackEmpty(t *testing.T) {
	var s stack.Stack[float64]
	if !s.IsEmpty() {
		t.Errorf("Stack is not empty. Size = %d.", s.Size())
	}
}

func TestStackPush(t *testing.T) {
	var s stack.Stack[float64]

	s.Push(75)

	if s.IsEmpty() {
		t.Errorf("Stack is empty.")
	}
}

func TestStackSize(t *testing.T) {
	var s stack.Stack[float64]
	s.Push(1)
	s.Push(2)
	s.Push(3)

	want := 3

	if got := s.Size(); got != want {
		t.Errorf("want %d, got %d.", want, got)
	}
}

func TestStackPeekZeroElements(t *testing.T) {
	var s stack.Stack[float64]
	_, got := s.Peek()
	want := false
	if got {
		t.Errorf("want %t, got %t.", want, got)
	}
}

func TestStackPeek(t *testing.T) {
	var s stack.Stack[float64]
	var want float64 = 75

	s.Push(75)

	if got, _ := s.Peek(); got != want {
		t.Errorf("want %f, got %f.", want, got)
	}
}

func TestStackPeekiZeroElements(t *testing.T) {
	var s stack.Stack[float64]
	var want bool = false

	_, got := s.Peeki(0)

	if got != want {
		t.Errorf("want %t, got %t.", want, got)
	}
}

func TestStackPeekiMoreThanSize(t *testing.T) {
	var s stack.Stack[float64]
	s.Push(1)
	s.Push(2)
	s.Push(3)

	want := false
	_, got := s.Peeki(3)
	if want != got {
		t.Errorf("want %t, got %t.", want, got)
	}
}

func TestStackPeekiThreeElements(t *testing.T) {
	var s stack.Stack[float64]
	s.Push(1)
	s.Push(2)
	s.Push(3)

	var want float64 = 3
	got, ok := s.Peeki(0)
	if got != want {
		t.Errorf("want %f, got %f.", want, got)
	}
	if !ok {
		t.Errorf("want %t, got %t.", true, ok)
	}

	want = 2
	got, ok = s.Peeki(1)
	if got != want {
		t.Errorf("want %f, got %f.", want, got)
	}
	if !ok {
		t.Errorf("want %t, got %t.", true, ok)
	}

	want = 1
	got, ok = s.Peeki(2)
	if got != want {
		t.Errorf("want %f, got %f.", want, got)
	}
	if !ok {
		t.Errorf("want %t, got %t.", true, ok)
	}
}

func TestStackPopEmpty(t *testing.T) {
	var s stack.Stack[float64]
	want := false

	if _, got := s.Pop(); got != want {
		t.Errorf("want %t, got %t.", want, got)
	}
}

func TestStackPop(t *testing.T) {
	var s stack.Stack[float64]
	var want float64 = 75

	s.Push(75)
	got, ok := s.Pop()

	if !s.IsEmpty() {
		t.Errorf("Stack is not empty after pop. Size = %d.", s.Size())
	}

	if !ok {
		t.Errorf("Pop did not return ok.")
	}

	if got != want {
		t.Errorf("want %f, got %f.", want, got)
	}
}

func TestStackStrings(t *testing.T) {
	var s stack.IStack[string] = &stack.Stack[string]{}
	if value, ok := s.Pop(); ok || value != "" {
		t.Fatalf("empty pop returned (%q, %t)", value, ok)
	}
	s.Push("first")
	s.Push("second")
	if value, ok := s.Peeki(1); !ok || value != "first" {
		t.Fatalf("Peeki(1) returned (%q, %t)", value, ok)
	}
	if value, ok := s.Pop(); !ok || value != "second" {
		t.Fatalf("pop returned (%q, %t)", value, ok)
	}
	if value, ok := s.Peek(); !ok || value != "first" {
		t.Fatalf("peek returned (%q, %t)", value, ok)
	}
}

func TestStackSlices(t *testing.T) {
	var s stack.Stack[[]int]
	if value, ok := s.Peek(); ok || value != nil {
		t.Fatalf("empty peek returned (%v, %t)", value, ok)
	}
	s.Push(nil)
	if value, ok := s.Pop(); !ok || value != nil {
		t.Fatalf("stored nil returned (%v, %t)", value, ok)
	}
}
