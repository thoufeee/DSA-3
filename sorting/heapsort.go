package sorting

import "container/heap"

type Maxheap []int

func (M Maxheap) Len() int           { return len(M) }
func (M Maxheap) Less(i, j int) bool { return M[i] < M[j] }
func (M Maxheap) Swap(i, j int)      { M[i], M[j] = M[j], M[i] }

func (M *Maxheap) Push(n any) {
	*M = append(*M, n.(int))
}

func (M *Maxheap) Pop() any {
	old := *M
	n := len(old)
	val := old[n-1]
	*M = old[:n-1]

	return val
}

func Heapsort(arr []int) []int {

	h := &Maxheap{}
	heap.Init(h)

	for _, val := range arr {
		heap.Push(h, val)
	}

	result := []int{}

	for h.Len() > 0 {
		result = append(result, heap.Pop(h).(int))
	}

	return result

}
