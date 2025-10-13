package queue

import "testing"

func TestNewQueue(t *testing.T) {
	intQueue := New[int]()

	if intQueue.Size() != 0 {
		t.Errorf("expected size 0, got %d", intQueue.Size())
	}

	if !intQueue.IsEmpty() {
		t.Error("expected new queue to be empty")
	}
}

func TestEnqueue(t *testing.T) {
	intQueue := New[int]()

	intQueue.Enqueue(1)
	intQueue.Enqueue(2)
	intQueue.Enqueue(3)

	if intQueue.Size() != 3 {
		t.Errorf("expected size 3, got %d", intQueue.Size())
	}
}

func TestDequeue(t *testing.T) {
	intQueue := New[int]()

	intQueue.Enqueue(10)
	intQueue.Enqueue(20)
	intQueue.Enqueue(30)

	// Dequeue should return elements in FIFO order
	value, ok := intQueue.Dequeue()
	if !ok {
		t.Error("expected dequeue to succeed")
	}
	if value != 10 {
		t.Errorf("expected 10, got %d", value)
	}

	value, ok = intQueue.Dequeue()
	if !ok {
		t.Error("expected dequeue to succeed")
	}
	if value != 20 {
		t.Errorf("expected 20, got %d", value)
	}

	value, ok = intQueue.Dequeue()
	if !ok {
		t.Error("expected dequeue to succeed")
	}
	if value != 30 {
		t.Errorf("expected 30, got %d", value)
	}

	// Dequeue on empty queue should return false
	_, ok = intQueue.Dequeue()
	if ok {
		t.Error("expected dequeue on empty queue to return false")
	}
}

func TestFront(t *testing.T) {
	intQueue := New[int]()

	// Front on empty queue should return false
	_, ok := intQueue.Front()
	if ok {
		t.Error("expected front on empty queue to return false")
	}

	intQueue.Enqueue(99)

	// Front should return the first element without removing it
	value, ok := intQueue.Front()
	if !ok {
		t.Error("expected front to succeed")
	}
	if value != 99 {
		t.Errorf("expected 99, got %d", value)
	}
	if intQueue.Size() != 1 {
		t.Errorf("front should not change size, got %d", intQueue.Size())
	}
}

func TestStringQueue(t *testing.T) {
	// Verify generics work with string type
	stringQueue := New[string]()

	stringQueue.Enqueue("first")
	stringQueue.Enqueue("second")

	value, ok := stringQueue.Dequeue()
	if !ok {
		t.Error("expected dequeue to succeed")
	}
	if value != "first" {
		t.Errorf("expected 'first', got %s", value)
	}
}
