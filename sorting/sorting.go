package sorting

import "golang.org/x/exp/constraints"

// BubbleSort sorts a slice by repeatedly swapping adjacent elements
// that are in the wrong order. Simple but O(n^2) time complexity.
func BubbleSort[T constraints.Ordered](items []T) []T {
	sortedItems := make([]T, len(items))
	copy(sortedItems, items)

	totalItems := len(sortedItems)

	for passIndex := 0; passIndex < totalItems-1; passIndex++ {
		swappedDuringPass := false

		for compareIndex := 0; compareIndex < totalItems-1-passIndex; compareIndex++ {
			if sortedItems[compareIndex] > sortedItems[compareIndex+1] {
				sortedItems[compareIndex], sortedItems[compareIndex+1] = sortedItems[compareIndex+1], sortedItems[compareIndex]
				swappedDuringPass = true
			}
		}

		// If no swaps happened, the slice is already sorted
		if !swappedDuringPass {
			break
		}
	}

	return sortedItems
}

// MergeSort sorts a slice using the divide-and-conquer merge sort algorithm.
// Splits the slice in half recursively, then merges the sorted halves. O(n log n).
func MergeSort[T constraints.Ordered](items []T) []T {
	if len(items) <= 1 {
		return items
	}

	middleIndex := len(items) / 2
	leftHalf := MergeSort(items[:middleIndex])
	rightHalf := MergeSort(items[middleIndex:])

	return mergeSortedHalves(leftHalf, rightHalf)
}

// mergeSortedHalves combines two sorted slices into a single sorted slice.
func mergeSortedHalves[T constraints.Ordered](leftHalf, rightHalf []T) []T {
	mergedResult := make([]T, 0, len(leftHalf)+len(rightHalf))
	leftIndex := 0
	rightIndex := 0

	// Compare elements from both halves and take the smaller one
	for leftIndex < len(leftHalf) && rightIndex < len(rightHalf) {
		if leftHalf[leftIndex] <= rightHalf[rightIndex] {
			mergedResult = append(mergedResult, leftHalf[leftIndex])
			leftIndex++
		} else {
			mergedResult = append(mergedResult, rightHalf[rightIndex])
			rightIndex++
		}
	}

	// Append any remaining elements from left half
	mergedResult = append(mergedResult, leftHalf[leftIndex:]...)
	// Append any remaining elements from right half
	mergedResult = append(mergedResult, rightHalf[rightIndex:]...)

	return mergedResult
}

// QuickSort sorts a slice using the quicksort algorithm with last-element pivot.
// Average case O(n log n), worst case O(n^2) for already sorted input.
func QuickSort[T constraints.Ordered](items []T) []T {
	sortedItems := make([]T, len(items))
	copy(sortedItems, items)

	quickSortRecursive(sortedItems, 0, len(sortedItems)-1)

	return sortedItems
}

// quickSortRecursive partitions the slice around a pivot and sorts each partition.
func quickSortRecursive[T constraints.Ordered](items []T, lowIndex int, highIndex int) {
	if lowIndex >= highIndex {
		return
	}

	pivotFinalIndex := partition(items, lowIndex, highIndex)
	quickSortRecursive(items, lowIndex, pivotFinalIndex-1)
	quickSortRecursive(items, pivotFinalIndex+1, highIndex)
}

// partition rearranges elements so values smaller than the pivot are on the left
// and values larger are on the right. Returns the final position of the pivot.
func partition[T constraints.Ordered](items []T, lowIndex int, highIndex int) int {
	pivotValue := items[highIndex]
	// insertionPoint tracks where the next smaller element should go
	insertionPoint := lowIndex

	for scanIndex := lowIndex; scanIndex < highIndex; scanIndex++ {
		if items[scanIndex] < pivotValue {
			items[insertionPoint], items[scanIndex] = items[scanIndex], items[insertionPoint]
			insertionPoint++
		}
	}

	// Place pivot in its final sorted position
	items[insertionPoint], items[highIndex] = items[highIndex], items[insertionPoint]

	return insertionPoint
}

// InsertionSort sorts a slice by building the sorted portion one element at a time.
// Efficient for small or nearly-sorted data. O(n^2) worst case.
func InsertionSort[T constraints.Ordered](items []T) []T {
	sortedItems := make([]T, len(items))
	copy(sortedItems, items)

	for currentIndex := 1; currentIndex < len(sortedItems); currentIndex++ {
		elementToInsert := sortedItems[currentIndex]
		comparisonIndex := currentIndex - 1

		// Shift larger elements to the right to make room for the current element
		for comparisonIndex >= 0 && sortedItems[comparisonIndex] > elementToInsert {
			sortedItems[comparisonIndex+1] = sortedItems[comparisonIndex]
			comparisonIndex--
		}

		sortedItems[comparisonIndex+1] = elementToInsert
	}

	return sortedItems
}
