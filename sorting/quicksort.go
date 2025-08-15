package sorting

func Quick(arr []int, low, high int) {

	if low < high {
		p := Partition(arr, low, high)
		Quick(arr, low, p-1)
		Quick(arr, p+1, high)
	}
}

func Partition(arr []int, low, high int) int {
	pivot := arr[low]

	i := low + 1

	for j := low + 1; j <= high; j++ {
		if arr[j] < pivot {
			arr[i], arr[j] = arr[j], arr[i]
			i++
		}
	}

	arr[low], arr[i-1] = arr[i-1], arr[low]

	return i - 1
}
