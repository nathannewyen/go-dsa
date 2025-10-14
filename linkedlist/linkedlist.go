package linkedlist

// Node represents a single node in the linked list.
type Node[T comparable] struct {
	Value T
	Next  *Node[T]
}

// LinkedList represents a singly linked list with head and tail pointers.
type LinkedList[T comparable] struct {
	head   *Node[T]
	tail   *Node[T]
	length int
}

// New creates and returns an empty linked list.
func New[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{
		head:   nil,
		tail:   nil,
		length: 0,
	}
}

// Prepend inserts a new node at the beginning of the list.
func (ll *LinkedList[T]) Prepend(value T) {
	newNode := &Node[T]{Value: value, Next: ll.head}
	ll.head = newNode

	// If this is the first node, it is also the tail
	if ll.tail == nil {
		ll.tail = newNode
	}

	ll.length++
}

// Append inserts a new node at the end of the list.
func (ll *LinkedList[T]) Append(value T) {
	newNode := &Node[T]{Value: value, Next: nil}

	// If list is empty, new node becomes both head and tail
	if ll.head == nil {
		ll.head = newNode
		ll.tail = newNode
		ll.length++
		return
	}

	ll.tail.Next = newNode
	ll.tail = newNode
	ll.length++
}

// Delete removes the first occurrence of the given value from the list.
// Returns true if a node was removed, false if the value was not found.
func (ll *LinkedList[T]) Delete(value T) bool {
	if ll.head == nil {
		return false
	}

	// Special case: deleting the head node
	if ll.head.Value == value {
		ll.head = ll.head.Next
		if ll.head == nil {
			ll.tail = nil
		}
		ll.length--
		return true
	}

	// Traverse the list to find the node before the target
	currentNode := ll.head
	for currentNode.Next != nil {
		if currentNode.Next.Value == value {
			// Update tail pointer if we are deleting the last node
			if currentNode.Next == ll.tail {
				ll.tail = currentNode
			}
			currentNode.Next = currentNode.Next.Next
			ll.length--
			return true
		}
		currentNode = currentNode.Next
	}

	return false
}

// Find searches for the first node containing the given value.
// Returns the node and true if found, nil and false otherwise.
func (ll *LinkedList[T]) Find(value T) (*Node[T], bool) {
	currentNode := ll.head
	for currentNode != nil {
		if currentNode.Value == value {
			return currentNode, true
		}
		currentNode = currentNode.Next
	}

	return nil, false
}

// ToSlice converts the linked list into a slice for easy comparison and debugging.
func (ll *LinkedList[T]) ToSlice() []T {
	result := make([]T, 0, ll.length)

	currentNode := ll.head
	for currentNode != nil {
		result = append(result, currentNode.Value)
		currentNode = currentNode.Next
	}

	return result
}

// Size returns the number of nodes in the list.
func (ll *LinkedList[T]) Size() int {
	return ll.length
}

// IsEmpty returns true if the list has no nodes.
func (ll *LinkedList[T]) IsEmpty() bool {
	return ll.length == 0
}

// Reverse reverses the linked list in place by swapping node pointers.
func (ll *LinkedList[T]) Reverse() {
	if ll.length <= 1 {
		return
	}

	// Walk through the list, reversing each node's Next pointer
	ll.tail = ll.head
	var previousNode *Node[T]
	currentNode := ll.head

	for currentNode != nil {
		nextNode := currentNode.Next
		currentNode.Next = previousNode
		previousNode = currentNode
		currentNode = nextNode
	}

	ll.head = previousNode
}
