package main

import (
	"dsa3/graph"
	"fmt"
)

func main() {

	g := graph.Graph{}

	g.Addedge(1, 2)
	g.Addedge(1, 3)
	g.Addedge(2, 4)
	g.Addedge(3, 4)
	g.Addedge(4, 5)

	visited := make(map[int]bool)
	g.DFS(1, visited)
	fmt.Println()
	g.BFS(1)

	// arr := []int{60, 50, 40, 30, 20}
	// a := sorting.Mergesort(arr)
	// fmt.Println(a)
}
