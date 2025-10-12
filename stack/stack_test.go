package stack

import "testing"

func TestNewStack(t *testing.T) {
	intStack := New[int]()

	if intStack.Size() != 0 {
		t.Errorf("expected size 0, got %d", intStack.Size())
	}

	if !intStack.IsEmpty() {
		t.Error("expected new stack to be empty")
	}
}

func TestPush(t *testing.T) {
	intStack := New[int]()

	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)

	if intStack.Size() != 3 {
		t.Errorf("expected size 3, got %d", intStack.Size())
	}
}

func TestPop(t *testing.T) {
	intStack := New[int]()

	intStack.Push(10)
	intStack.Push(20)

	// Pop should return the last pushed element first (LIFO)
	value, ok := intStack.Pop()
	if !ok {
		t.Error("expected pop to succeed")
	}
	if value != 20 {
		t.Errorf("expected 20, got %d", value)
	}

	value, ok = intStack.Pop()
	if !ok {
		t.Error("expected pop to succeed")
	}
	if value != 10 {
		t.Errorf("expected 10, got %d", value)
	}

	// Pop on empty stack should return false
	_, ok = intStack.Pop()
	if ok {
		t.Error("expected pop on empty stack to return false")
	}
}

func TestPeek(t *testing.T) {
	intStack := New[int]()

	// Peek on empty stack should return false
	_, ok := intStack.Peek()
	if ok {
		t.Error("expected peek on empty stack to return false")
	}

	intStack.Push(42)

	// Peek should return top element without removing it
	value, ok := intStack.Peek()
	if !ok {
		t.Error("expected peek to succeed")
	}
	if value != 42 {
		t.Errorf("expected 42, got %d", value)
	}
	if intStack.Size() != 1 {
		t.Errorf("peek should not change size, got %d", intStack.Size())
	}
}

func TestStringStack(t *testing.T) {
	// Verify generics work with string type
	stringStack := New[string]()

	stringStack.Push("hello")
	stringStack.Push("world")

	value, ok := stringStack.Pop()
	if !ok {
		t.Error("expected pop to succeed")
	}
	if value != "world" {
		t.Errorf("expected 'world', got %s", value)
	}
}
