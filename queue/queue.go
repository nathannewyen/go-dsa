package queue

// Queue represents a generic queue data structure.
// It follows First-In-First-Out (FIFO) ordering.
type Queue[T any] struct {
	elements []T
}

// New creates and returns an empty queue.
func New[T any]() *Queue[T] {
	return &Queue[T]{
		elements: make([]T, 0),
	}
}

// Enqueue adds an element to the back of the queue.
func (q *Queue[T]) Enqueue(value T) {
	q.elements = append(q.elements, value)
}

// Dequeue removes and returns the front element of the queue.
// Returns the zero value and false if the queue is empty.
func (q *Queue[T]) Dequeue() (T, bool) {
	if len(q.elements) == 0 {
		var zeroValue T
		return zeroValue, false
	}

	// Grab the first element before shifting the slice forward
	frontElement := q.elements[0]
	q.elements = q.elements[1:]

	return frontElement, true
}

// Front returns the front element without removing it.
// Returns the zero value and false if the queue is empty.
func (q *Queue[T]) Front() (T, bool) {
	if len(q.elements) == 0 {
		var zeroValue T
		return zeroValue, false
	}

	return q.elements[0], true
}

// Size returns the number of elements in the queue.
func (q *Queue[T]) Size() int {
	return len(q.elements)
}

// IsEmpty returns true if the queue has no elements.
func (q *Queue[T]) IsEmpty() bool {
	return len(q.elements) == 0
}
