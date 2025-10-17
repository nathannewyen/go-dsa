package sorting

import (
	"reflect"
	"testing"
)

// testSortingAlgorithm is a helper that runs a standard set of test cases
// against any sorting function with the same signature.
func testSortingAlgorithm(t *testing.T, algorithmName string, sortFunction func([]int) []int) {
	t.Helper()

	testCases := []struct {
		description    string
		inputValues    []int
		expectedOutput []int
	}{
		{
			description:    "empty slice",
			inputValues:    []int{},
			expectedOutput: []int{},
		},
		{
			description:    "single element",
			inputValues:    []int{42},
			expectedOutput: []int{42},
		},
		{
			description:    "already sorted",
			inputValues:    []int{1, 2, 3, 4, 5},
			expectedOutput: []int{1, 2, 3, 4, 5},
		},
		{
			description:    "reverse sorted",
			inputValues:    []int{5, 4, 3, 2, 1},
			expectedOutput: []int{1, 2, 3, 4, 5},
		},
		{
			description:    "random order",
			inputValues:    []int{38, 27, 43, 3, 9, 82, 10},
			expectedOutput: []int{3, 9, 10, 27, 38, 43, 82},
		},
		{
			description:    "duplicate values",
			inputValues:    []int{5, 3, 5, 1, 3},
			expectedOutput: []int{1, 3, 3, 5, 5},
		},
		{
			description:    "negative numbers",
			inputValues:    []int{-3, 0, -1, 5, 2},
			expectedOutput: []int{-3, -1, 0, 2, 5},
		},
	}

	for _, testCase := range testCases {
		t.Run(algorithmName+"/"+testCase.description, func(t *testing.T) {
			actualOutput := sortFunction(testCase.inputValues)

			if !reflect.DeepEqual(actualOutput, testCase.expectedOutput) {
				t.Errorf("expected %v, got %v", testCase.expectedOutput, actualOutput)
			}
		})
	}
}

func TestBubbleSort(t *testing.T) {
	testSortingAlgorithm(t, "BubbleSort", BubbleSort[int])
}

func TestMergeSort(t *testing.T) {
	testSortingAlgorithm(t, "MergeSort", MergeSort[int])
}

func TestQuickSort(t *testing.T) {
	testSortingAlgorithm(t, "QuickSort", QuickSort[int])
}

func TestInsertionSort(t *testing.T) {
	testSortingAlgorithm(t, "InsertionSort", InsertionSort[int])
}

func TestBubbleSortStrings(t *testing.T) {
	inputValues := []string{"banana", "apple", "cherry", "date"}
	expectedOutput := []string{"apple", "banana", "cherry", "date"}

	actualOutput := BubbleSort(inputValues)

	if !reflect.DeepEqual(actualOutput, expectedOutput) {
		t.Errorf("expected %v, got %v", expectedOutput, actualOutput)
	}
}

func TestOriginalSliceUnmodified(t *testing.T) {
	// Verify that sorting functions do not mutate the original input
	originalValues := []int{5, 3, 1, 4, 2}
	originalCopy := make([]int, len(originalValues))
	copy(originalCopy, originalValues)

	BubbleSort(originalValues)
	if !reflect.DeepEqual(originalValues, originalCopy) {
		t.Error("BubbleSort modified the original slice")
	}

	MergeSort(originalValues)
	if !reflect.DeepEqual(originalValues, originalCopy) {
		t.Error("MergeSort modified the original slice")
	}

	QuickSort(originalValues)
	if !reflect.DeepEqual(originalValues, originalCopy) {
		t.Error("QuickSort modified the original slice")
	}

	InsertionSort(originalValues)
	if !reflect.DeepEqual(originalValues, originalCopy) {
		t.Error("InsertionSort modified the original slice")
	}
}
