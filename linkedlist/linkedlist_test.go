package linkedlist

import (
	"reflect"
	"testing"
)

func TestNewLinkedList(t *testing.T) {
	list := New[int]()

	if list.Size() != 0 {
		t.Errorf("expected size 0, got %d", list.Size())
	}
	if !list.IsEmpty() {
		t.Error("expected new list to be empty")
	}
}

func TestPrepend(t *testing.T) {
	list := New[int]()

	// Prepend adds to the front, so order should be reversed
	list.Prepend(3)
	list.Prepend(2)
	list.Prepend(1)

	expectedSlice := []int{1, 2, 3}
	actualSlice := list.ToSlice()

	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}
	if list.Size() != 3 {
		t.Errorf("expected size 3, got %d", list.Size())
	}
}

func TestAppend(t *testing.T) {
	list := New[int]()

	// Append adds to the back, so order should match insertion order
	list.Append(1)
	list.Append(2)
	list.Append(3)

	expectedSlice := []int{1, 2, 3}
	actualSlice := list.ToSlice()

	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}
}

func TestDelete(t *testing.T) {
	list := New[int]()
	list.Append(10)
	list.Append(20)
	list.Append(30)

	// Delete middle element
	removed := list.Delete(20)
	if !removed {
		t.Error("expected delete to return true for existing value")
	}

	expectedSlice := []int{10, 30}
	actualSlice := list.ToSlice()
	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}

	// Delete head element
	removed = list.Delete(10)
	if !removed {
		t.Error("expected delete to return true for head")
	}

	expectedSlice = []int{30}
	actualSlice = list.ToSlice()
	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}

	// Delete tail element (last remaining)
	removed = list.Delete(30)
	if !removed {
		t.Error("expected delete to return true for tail")
	}
	if !list.IsEmpty() {
		t.Error("expected list to be empty after deleting all elements")
	}

	// Delete from empty list should return false
	removed = list.Delete(99)
	if removed {
		t.Error("expected delete on empty list to return false")
	}
}

func TestFind(t *testing.T) {
	list := New[string]()
	list.Append("alpha")
	list.Append("beta")
	list.Append("gamma")

	// Find existing element
	node, found := list.Find("beta")
	if !found {
		t.Error("expected find to return true for existing value")
	}
	if node.Value != "beta" {
		t.Errorf("expected 'beta', got %s", node.Value)
	}

	// Find non-existing element
	_, found = list.Find("delta")
	if found {
		t.Error("expected find to return false for non-existing value")
	}
}

func TestReverse(t *testing.T) {
	list := New[int]()
	list.Append(1)
	list.Append(2)
	list.Append(3)
	list.Append(4)

	list.Reverse()

	expectedSlice := []int{4, 3, 2, 1}
	actualSlice := list.ToSlice()
	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}
}

func TestReverseSingleElement(t *testing.T) {
	list := New[int]()
	list.Append(42)

	// Reversing a single-element list should be a no-op
	list.Reverse()

	expectedSlice := []int{42}
	actualSlice := list.ToSlice()
	if !reflect.DeepEqual(actualSlice, expectedSlice) {
		t.Errorf("expected %v, got %v", expectedSlice, actualSlice)
	}
}

func TestReverseEmpty(t *testing.T) {
	list := New[int]()

	// Reversing an empty list should not panic
	list.Reverse()

	if list.Size() != 0 {
		t.Errorf("expected size 0, got %d", list.Size())
	}
}
