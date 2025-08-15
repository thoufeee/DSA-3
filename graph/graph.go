package graph

import "fmt"

type Graph struct {
	AdjacencyList map[int][]int
}

// add newnode to graph if it doesnt exist
func (g *Graph) Addnode(node int) {
	if g.AdjacencyList == nil {
		g.AdjacencyList = make(map[int][]int)
	}

	if _, exists := g.AdjacencyList[node]; !exists {
		g.AdjacencyList[node] = []int{}
	}
}

// add directed edge
func (g *Graph) Addedge(fromnode, tonode int) {
	g.Addnode(fromnode)
	g.Addnode(tonode)

	for _, existingnode := range g.AdjacencyList[fromnode] {
		if existingnode == tonode {
			return
		}
	}

	g.AdjacencyList[fromnode] = append(g.AdjacencyList[fromnode], tonode)
}

// dfs
func (g *Graph) DFS(startnode int, visited map[int]bool) {
	if visited[startnode] {
		return
	}

	visited[startnode] = true
	fmt.Print(startnode, " ")

	for _, neighbor := range g.AdjacencyList[startnode] {
		// fmt.Println(neighbor)
		if !visited[neighbor] {
			g.DFS(neighbor, visited)
		}
	}
}

// bfs
func (g *Graph) BFS(startnode int) {
	visited := make(map[int]bool)

	queue := []int{}

	visited[startnode] = true

	queue = append(queue, startnode)

	for len(queue) > 0 {
		currentnode := queue[0]
		queue = queue[1:]

		fmt.Print(currentnode, " ")

		for _, neighbor := range g.AdjacencyList[currentnode] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
}
