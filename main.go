package main

func main() {
	// arr := []int{10, 2, 70, 4, 50, 30, 90, 130}
	// // sortedArr := InsertionSort(arr)
	// // print("Sorted array: ")
	// // for _, v := range sortedArr {
	// // 	print(v, " ")
	// // }

	// sortedArr := mergeSort(arr)
	// print("Sorted array: ")
	// for _, v := range sortedArr {
	// 	print(v, " ")
	// }
	// println()

	arr := []int{38, 27, 43, 3, 9, 82, 10, 15, 6, 7, 8, 4, 5, 3, 2}
	sortedArr := TestBagiRec(arr)
	print("Sorted array: ")
	for _, v := range sortedArr {
		print(v, " ")
	}
	println()
}

// time complexity: O(n)
// space complexity: O(1)
// Linear Search performs a linear search on the given array to find the target value.
func LinearSearch(arr []int, target int) int {
	for i, v := range arr {
		if v == target {
			return i
		}
	}
	return -1
}

// time complexity: O(log n)
// space complexity: O(1)
// binarySearch performs a binary search on the given sorted array to find the target value.
// The array must be sorted for binary search to work correctly.
// flow of binary search:
//  1. Initialize two pointers, low and high, to the start and end of the array.
//  2. While low is less than or equal to high:
//     a. Calculate the mid index.
//     b. If the middle element is equal to the target, return the mid index.
//     c. If the middle element is less than the target, move the low pointer to mid + 1.
//     d. If the middle element is greater than the target, move the high pointer to mid - 1.
//  3. If the target is not found, return -1.
func BinarySearch(arr []int, target int) int {
	low, high := 0, len(arr)-1
	for low <= high {
		//index array : 0,1,2,3,4,5,6,7,8,9
		mid := low + (high-low)/2
		if arr[mid] == target {
			// target found
			return mid
		} else if arr[mid] < target {
			// move to the right side of the array
			low = mid + 1
		} else {
			// move to the left side of the array
			high = mid - 1
		}
	}
	// target not found
	return -1
}

// IsPalindrome checks if the given string is a palindrome.
// A palindrome is a string that reads the same forwards and backwards.
// time complexity: O(n)
// space complexity: O(1)
// flow of isPalindrome:
//  1. Initialize two pointers, one at the start and one at the end of the string.
//  2. While the start pointer is less than the end pointer:
//     a. If the characters at the start and end pointers are not equal, return false.
//     b. Move the start pointer forward and the end pointer backward.
//  3. If all characters matched, return true.
//
// Example: "racecar" is a palindrome, "hello" is not.
func IsPalindrome(s string) bool {
	n := len(s)
	for i := 0; i < n/2; i++ {
		l := s[i]
		r := s[n-i-1]
		println("comparing", string(l), "and", string(r))
		if l != r {
			return false
		}
	}
	return true
}

// IsPalindromeRecursive checks if the given string is a palindrome using recursion.
// time complexity: O(n)
// space complexity: O(n) due to recursive call stack
// flow of isPalindromeRecursive:
//  1. If the length of the string is less than or equal to 1, return true.
//  2. If the first and last characters are not equal, return false.
//  3. Recursively call the function with the substring excluding the first and last characters.
//
// Example: "racecar" is a palindrome, "hello" is not.
func IsPalindromeRecursive(s string) bool {
	if len(s) <= 1 {
		return true
	}
	if s[0] != s[len(s)-1] {
		return false
	}
	return IsPalindromeRecursive(s[1 : len(s)-1])
}

// IsPalindromeNumber checks if the given number is a palindrome.
// A palindrome number is a number that remains the same when its digits are reversed.
// time complexity: O(n)
// space complexity: O(1)
// flow of isPalindromeNumber:
//  1. If the number is negative, return false.
//  2. Initialize a variable to store the reversed number.
//  3. While the number is not zero:
//     a. Extract the last digit of the number.
//     b. Append the digit to the reversed number.
//     c. Remove the last digit from the original number.
//  4. If the original number is equal to the reversed number, return true; otherwise, return false.
//
// Example: 12421 is a palindrome, -121 is not, 10 is not.
func IsPalindromeNumber(n int) bool {
	if n < 0 {
		return false
	}
	original := n
	reversed := 0
	for n != 0 {
		digit := n % 10
		reversed = reversed*10 + digit
		n /= 10
	}
	return original == reversed
}

// IsPalindromeNumberRecursive checks if the given number is a palindrome using recursion.
// time complexity: O(n)
// space complexity: O(n) due to recursive call stack
func IsPalindromeNumberRecursive(n int) bool {
	if n < 0 {
		return false
	}
	reversed := reverseNumber(n, 0)
	return n == reversed
}

func reverseNumber(n, reversed int) int {
	if n == 0 {
		return reversed
	}
	digit := n % 10
	reversed = reversed*10 + digit
	return reverseNumber(n/10, reversed)
}

// BubbleSort sorts the given array using the bubble sort algorithm.
// time complexity: O(n^2)
// space complexity: O(1)
// flow of bubbleSort:
//  1. Iterate through the array multiple times.
//  2. In each iteration, compare adjacent elements.
//  3. If the current element is greater than the next element, swap them.
//  4. Repeat until no swaps are needed, indicating that the array is sorted.
//  5. Each iteration places the next largest element in its correct position.
//
// Example: [10, 2, 70, 4, 50, 30, 90] becomes [2, 4, 10, 30, 50, 70, 90]
func BubbleSort(arr []int) []int {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			valCurrentIndex := arr[j]
			valNextIndex := arr[j+1]
			println("comparing", valCurrentIndex, "and", valNextIndex)
			if valCurrentIndex > valNextIndex {
				// swap arr[j] and arr[j+1]
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
	return arr
}

// SelectionSort sorts the given array using the selection sort algorithm.
// time complexity: O(n^2)
// space complexity: O(1)
// flow of selectionSort:
//  1. Iterate through the array.
//  2. In each iteration, find the minimum element in the unsorted portion of the array.
//  3. Swap the found minimum element with the first element of the unsorted portion.
//  4. Repeat until the entire array is sorted.
//  5. Each iteration places the next smallest element in its correct position.
//
// Example: [10, 2, 70, 4, 50, 30, 90] becomes [2, 4, 10, 30, 50, 70, 90]
func SelectionSort(arr []int) []int {
	n := len(arr)

	for i := 0; i < n-1; i++ {
		minIndex := i
		for j := i + 1; j < n; j++ {
			if arr[j] < arr[minIndex] {
				minIndex = j
			}
		}
		if minIndex != i {
			arr[i], arr[minIndex] = arr[minIndex], arr[i]
		}
	}
	return arr
}

// InsertionSort sorts the given array using the insertion sort algorithm.
// time complexity: O(n^2)
// space complexity: O(1)
// flow of insertionSort:
//  1. Iterate through the array starting from the second element.
//  2. For each element, compare it with the elements before it.
//  3. Shift all larger elements one position to the right to make space for the current element.
//  4. Insert the current element into its correct position.
//  5. Repeat until the entire array is sorted.
//  6. Each iteration places the next element in its correct position relative to the sorted portion.
//
// Example: [10, 2, 70, 4, 50, 30, 90] becomes [2, 4, 10, 30, 50, 70, 90]
func InsertionSort(arr []int) []int {
	i := 1
	for i < len(arr) {
		key := arr[i]
		println("key is", key)
		j := i - 1

		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			arr[j] = key
			j--
		}
		i++
	}

	return arr
}

// CountingSort sorts the given array using the counting sort algorithm.
// time complexity: O(n + k) where n is the number of elements in the input array and k is the range of the input values.
// space complexity: O(k) where k is the range of the input values.
// flow of countingSort:
//  1. Find the maximum value in the array to determine the size of the count array.
//  2. Create a count array to store the count of each unique value.
//  3. Store the count of each value in the count array.
//  4. Modify the count array by adding the count of previous elements to get the position of each element in the output array.
//  5. Create an output array to store the sorted values.
//  6. Build the output array using the count array and the original array.
//  7. Return the output array which is now sorted.
//
// Example: [10, 2, 70, 4, 50, 30, 90, 130] becomes [2, 4, 10, 30, 50, 70, 90, 130]

func CountingSort(arr []int) []int {
	if len(arr) == 0 {
		return arr
	}

	// Find the maximum value in the array
	maxVal := arr[0]
	for _, v := range arr {
		if v > maxVal {
			maxVal = v
		}
	}

	// Create a count array to store the count of each unique value
	count := make([]int, maxVal+1)

	// Store the count of each value in the count array
	for _, v := range arr {
		count[v]++
	}

	// Modify the count array by adding the count of previous elements
	for i := 1; i <= maxVal; i++ {
		count[i] += count[i-1]
	}

	// Create an output array to store the sorted values
	output := make([]int, len(arr))

	// Build the output array using the count array
	for i := len(arr) - 1; i >= 0; i-- {
		output[count[arr[i]]-1] = arr[i]
		count[arr[i]]--
	}

	return output
}

// MergeSort sorts the given array using the merge sort algorithm.
// time complexity: O(n log n)
// space complexity: O(n)
// flow of mergeSort:
//  1. If the array has one or zero elements, it is already sorted; return it.
//  2. Divide the array into two halves.
//  3. Recursively sort both halves.
//  4. Merge the two sorted halves into a single sorted array.
//  5. Return the merged sorted array.
//
// Example: [10, 2, 70, 4, 50, 30, 90] becomes [2, 4, 10, 30, 50, 70, 90]
func MergeSort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])

	return merge(left, right)
}

// merge merges two sorted arrays into a single sorted array.
// time complexity: O(n)
// space complexity: O(n)
// flow of merge:
//  1. Initialize an empty result array.
//  2. Use two pointers to track the current index of both input arrays.
//  3. Compare the elements at the current pointers of both arrays.
//  4. Append the smaller element to the result array and move the corresponding pointer forward.
//  5. If one array is exhausted, append the remaining elements of the other array to the result array.
//  6. Return the merged result array.

// Example: merge([2, 4, 10], [30, 50, 70]) becomes [2, 4, 10, 30, 50, 70]
func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	arrLeft := left[i:]
	arrRight := right[j:]

	result = append(result, arrLeft...)
	result = append(result, arrRight...)

	return result
}

// TestBagiRec is a recursive function that implements the divide and conquer approach to sort an array.
// It divides the array into two halves, recursively sorts each half, and then merges the sorted halves.
// time complexity: O(n log n)
// space complexity: O(n)
// flow of TestBagiRec:
//  1. If the array has one or zero elements, it is already sorted; return it.
//  2. Divide the array into two halves.
//  3. Recursively sort both halves.
//  4. Merge the two sorted halves into a single sorted array.
//  5. Return the merged sorted array.
//
// Example: [38, 27, 43, 3, 9, 82, 10] becomes [3, 9, 10, 27, 38, 43, 82]
func TestBagiRec(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}
	tengah := len(arr) / 2
	kiri := TestBagiRec(arr[:tengah])
	kanan := TestBagiRec(arr[tengah:])

	return satukanSorted(kiri, kanan)
}

func satukanSorted(kiri, kanan []int) []int {
	hasilArr := make([]int, 0, len(kiri)+len(kanan))

	i, j := 0, 0

	for i < len(kiri) && j < len(kanan) {
		if kiri[i] < kanan[j] {
			hasilArr = append(hasilArr, kiri[i])
			i++
		} else {
			hasilArr = append(hasilArr, kanan[j])
			j++
		}
	}

	sisaKiri := kiri[i:]
	sisaKanan := kanan[j:]

	hasilArr = append(hasilArr, sisaKiri...)
	hasilArr = append(hasilArr, sisaKanan...)

	return hasilArr
}

type Node struct {
	data int
	next *Node
}

type LinkedList struct {
	head *Node
	len  int
}

// Append adds a new node with the given data to the end of the linked list.
func (ll *LinkedList) Append(data int) {
	newNode := &Node{data: data}
	if ll.head == nil {
		ll.head = newNode
		return
	}
	current := ll.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

// Print displays the elements of the linked list.
func (ll *LinkedList) Print() {
	current := ll.head
	for current != nil {
		print(current.data, " -> ")
		current = current.next
	}
	println("nil")
}

func (ll *LinkedList) Length() int {
	return ll.len
}

func (ll *LinkedList) IsEmpty() bool {
	return ll.len == 0
}
func (ll *LinkedList) GetHead() *Node {
	return ll.head
}

func (ll *LinkedList) GetTail() *Node {
	if ll.head == nil {
		return nil
	}
	current := ll.head
	for current.next != nil {
		current = current.next
	}
	return current
}

func (ll *LinkedList) Clear() {
	ll.head = nil
	ll.len = 0
}

func (ll *LinkedList) Traverse() []int {
	result := []int{}
	current := ll.head
	for current != nil {
		result = append(result, current.data)
		current = current.next
	}
	return result
}
