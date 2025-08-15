package sorting

import "fmt"

func Merge(left, right []int) []int {
	result := []int{}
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

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)

	return result
}

func Mergesort(arr []int) []int {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	fmt.Println(mid)

	left := Mergesort(arr[:mid])
	fmt.Println(left)
	right := Mergesort(arr[mid:])
	fmt.Println(right)

	return Merge(left, right)
}
