package bst

import (
	"reflect"
	"testing"
)

func TestNewBST(t *testing.T) {
	tree := New[int]()

	if tree.Size() != 0 {
		t.Errorf("expected size 0, got %d", tree.Size())
	}
}

func TestInsertAndSearch(t *testing.T) {
	tree := New[int]()

	tree.Insert(50)
	tree.Insert(30)
	tree.Insert(70)
	tree.Insert(20)
	tree.Insert(40)

	// Search for existing values
	if !tree.Search(50) {
		t.Error("expected to find 50 in tree")
	}
	if !tree.Search(30) {
		t.Error("expected to find 30 in tree")
	}
	if !tree.Search(70) {
		t.Error("expected to find 70 in tree")
	}

	// Search for non-existing values
	if tree.Search(99) {
		t.Error("did not expect to find 99 in tree")
	}
	if tree.Search(0) {
		t.Error("did not expect to find 0 in tree")
	}
}

func TestInOrderTraversal(t *testing.T) {
	tree := New[int]()

	// Insert values in non-sorted order
	tree.Insert(50)
	tree.Insert(30)
	tree.Insert(70)
	tree.Insert(20)
	tree.Insert(40)
	tree.Insert(60)
	tree.Insert(80)

	// In-order traversal should produce sorted ascending order
	expectedSortedValues := []int{20, 30, 40, 50, 60, 70, 80}
	actualSortedValues := tree.InOrder()

	if !reflect.DeepEqual(actualSortedValues, expectedSortedValues) {
		t.Errorf("expected %v, got %v", expectedSortedValues, actualSortedValues)
	}
}

func TestPreOrderTraversal(t *testing.T) {
	tree := New[int]()

	tree.Insert(50)
	tree.Insert(30)
	tree.Insert(70)

	// Pre-order visits root first, then left, then right
	expectedPreOrderValues := []int{50, 30, 70}
	actualPreOrderValues := tree.PreOrder()

	if !reflect.DeepEqual(actualPreOrderValues, expectedPreOrderValues) {
		t.Errorf("expected %v, got %v", expectedPreOrderValues, actualPreOrderValues)
	}
}

func TestMinAndMax(t *testing.T) {
	tree := New[int]()

	// Min/Max on empty tree should return false
	_, foundMin := tree.Min()
	if foundMin {
		t.Error("expected min on empty tree to return false")
	}
	_, foundMax := tree.Max()
	if foundMax {
		t.Error("expected max on empty tree to return false")
	}

	tree.Insert(50)
	tree.Insert(30)
	tree.Insert(70)
	tree.Insert(10)
	tree.Insert(90)

	minValue, foundMin := tree.Min()
	if !foundMin {
		t.Error("expected min to be found")
	}
	if minValue != 10 {
		t.Errorf("expected min 10, got %d", minValue)
	}

	maxValue, foundMax := tree.Max()
	if !foundMax {
		t.Error("expected max to be found")
	}
	if maxValue != 90 {
		t.Errorf("expected max 90, got %d", maxValue)
	}
}

func TestStringBST(t *testing.T) {
	// Verify BST works with string type (lexicographic ordering)
	tree := New[string]()

	tree.Insert("banana")
	tree.Insert("apple")
	tree.Insert("cherry")

	expectedSortedValues := []string{"apple", "banana", "cherry"}
	actualSortedValues := tree.InOrder()

	if !reflect.DeepEqual(actualSortedValues, expectedSortedValues) {
		t.Errorf("expected %v, got %v", expectedSortedValues, actualSortedValues)
	}
}

func TestSize(t *testing.T) {
	tree := New[int]()

	tree.Insert(5)
	tree.Insert(3)
	tree.Insert(7)

	if tree.Size() != 3 {
		t.Errorf("expected size 3, got %d", tree.Size())
	}
}
