package bst

import "golang.org/x/exp/constraints"

// TreeNode represents a single node in the binary search tree.
type TreeNode[T constraints.Ordered] struct {
	Value T
	Left  *TreeNode[T]
	Right *TreeNode[T]
}

// BST represents a binary search tree that maintains sorted ordering.
// Left children are smaller, right children are larger.
type BST[T constraints.Ordered] struct {
	root *TreeNode[T]
	size int
}

// New creates and returns an empty binary search tree.
func New[T constraints.Ordered]() *BST[T] {
	return &BST[T]{
		root: nil,
		size: 0,
	}
}

// Insert adds a value to the BST in the correct sorted position.
// Duplicate values are placed in the right subtree.
func (tree *BST[T]) Insert(value T) {
	tree.root = insertNode(tree.root, value)
	tree.size++
}

// insertNode recursively finds the correct position and creates a new node.
func insertNode[T constraints.Ordered](node *TreeNode[T], value T) *TreeNode[T] {
	if node == nil {
		return &TreeNode[T]{Value: value}
	}

	if value < node.Value {
		node.Left = insertNode(node.Left, value)
	} else {
		node.Right = insertNode(node.Right, value)
	}

	return node
}

// Search checks if a value exists in the BST.
func (tree *BST[T]) Search(value T) bool {
	return searchNode(tree.root, value)
}

// searchNode recursively traverses the tree looking for the target value.
func searchNode[T constraints.Ordered](node *TreeNode[T], value T) bool {
	if node == nil {
		return false
	}

	if value == node.Value {
		return true
	}

	// Go left for smaller values, right for larger values
	if value < node.Value {
		return searchNode(node.Left, value)
	}
	return searchNode(node.Right, value)
}

// InOrder returns all values via in-order traversal (left, root, right).
// This produces values in sorted ascending order.
func (tree *BST[T]) InOrder() []T {
	result := make([]T, 0, tree.size)
	inOrderTraversal(tree.root, &result)
	return result
}

// inOrderTraversal recursively visits left subtree, then root, then right subtree.
func inOrderTraversal[T constraints.Ordered](node *TreeNode[T], result *[]T) {
	if node == nil {
		return
	}

	inOrderTraversal(node.Left, result)
	*result = append(*result, node.Value)
	inOrderTraversal(node.Right, result)
}

// PreOrder returns all values via pre-order traversal (root, left, right).
func (tree *BST[T]) PreOrder() []T {
	result := make([]T, 0, tree.size)
	preOrderTraversal(tree.root, &result)
	return result
}

// preOrderTraversal recursively visits root, then left subtree, then right subtree.
func preOrderTraversal[T constraints.Ordered](node *TreeNode[T], result *[]T) {
	if node == nil {
		return
	}

	*result = append(*result, node.Value)
	preOrderTraversal(node.Left, result)
	preOrderTraversal(node.Right, result)
}

// Min returns the minimum value in the BST.
// Returns the zero value and false if the tree is empty.
func (tree *BST[T]) Min() (T, bool) {
	if tree.root == nil {
		var zeroValue T
		return zeroValue, false
	}

	// The leftmost node holds the minimum value
	currentNode := tree.root
	for currentNode.Left != nil {
		currentNode = currentNode.Left
	}

	return currentNode.Value, true
}

// Max returns the maximum value in the BST.
// Returns the zero value and false if the tree is empty.
func (tree *BST[T]) Max() (T, bool) {
	if tree.root == nil {
		var zeroValue T
		return zeroValue, false
	}

	// The rightmost node holds the maximum value
	currentNode := tree.root
	for currentNode.Right != nil {
		currentNode = currentNode.Right
	}

	return currentNode.Value, true
}

// Size returns the number of nodes in the tree.
func (tree *BST[T]) Size() int {
	return tree.size
}
