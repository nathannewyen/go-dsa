package graph

// Graph represents an undirected graph using an adjacency list.
// Each vertex maps to a slice of its neighboring vertices.
type Graph[T comparable] struct {
	adjacencyList map[T][]T
}

// New creates and returns an empty graph.
func New[T comparable]() *Graph[T] {
	return &Graph[T]{
		adjacencyList: make(map[T][]T),
	}
}

// AddVertex adds a vertex to the graph if it does not already exist.
func (g *Graph[T]) AddVertex(vertex T) {
	if _, exists := g.adjacencyList[vertex]; exists {
		return
	}
	g.adjacencyList[vertex] = make([]T, 0)
}

// AddEdge creates an undirected edge between two vertices.
// Both vertices are added automatically if they do not exist.
func (g *Graph[T]) AddEdge(vertexA T, vertexB T) {
	g.AddVertex(vertexA)
	g.AddVertex(vertexB)

	g.adjacencyList[vertexA] = append(g.adjacencyList[vertexA], vertexB)
	g.adjacencyList[vertexB] = append(g.adjacencyList[vertexB], vertexA)
}

// Neighbors returns all adjacent vertices of the given vertex.
func (g *Graph[T]) Neighbors(vertex T) []T {
	return g.adjacencyList[vertex]
}

// HasVertex checks if a vertex exists in the graph.
func (g *Graph[T]) HasVertex(vertex T) bool {
	_, exists := g.adjacencyList[vertex]
	return exists
}

// VertexCount returns the number of vertices in the graph.
func (g *Graph[T]) VertexCount() int {
	return len(g.adjacencyList)
}

// BFS performs breadth-first search starting from the given vertex.
// Returns a slice of vertices in the order they were visited.
func (g *Graph[T]) BFS(startVertex T) []T {
	if !g.HasVertex(startVertex) {
		return nil
	}

	visitedVertices := make(map[T]bool)
	visitOrder := make([]T, 0)
	// Use a slice as a queue: dequeue from front, enqueue to back
	vertexQueue := []T{startVertex}
	visitedVertices[startVertex] = true

	for len(vertexQueue) > 0 {
		// Dequeue the front vertex
		currentVertex := vertexQueue[0]
		vertexQueue = vertexQueue[1:]
		visitOrder = append(visitOrder, currentVertex)

		// Enqueue all unvisited neighbors
		for _, neighborVertex := range g.adjacencyList[currentVertex] {
			if !visitedVertices[neighborVertex] {
				visitedVertices[neighborVertex] = true
				vertexQueue = append(vertexQueue, neighborVertex)
			}
		}
	}

	return visitOrder
}

// DFS performs depth-first search starting from the given vertex.
// Returns a slice of vertices in the order they were visited.
func (g *Graph[T]) DFS(startVertex T) []T {
	if !g.HasVertex(startVertex) {
		return nil
	}

	visitedVertices := make(map[T]bool)
	visitOrder := make([]T, 0)

	dfsRecursive(g, startVertex, visitedVertices, &visitOrder)

	return visitOrder
}

// dfsRecursive is the recursive helper for depth-first traversal.
func dfsRecursive[T comparable](g *Graph[T], currentVertex T, visitedVertices map[T]bool, visitOrder *[]T) {
	visitedVertices[currentVertex] = true
	*visitOrder = append(*visitOrder, currentVertex)

	for _, neighborVertex := range g.adjacencyList[currentVertex] {
		if !visitedVertices[neighborVertex] {
			dfsRecursive(g, neighborVertex, visitedVertices, visitOrder)
		}
	}
}

// HasPath checks if there is a path between two vertices using BFS.
func (g *Graph[T]) HasPath(startVertex T, endVertex T) bool {
	if !g.HasVertex(startVertex) || !g.HasVertex(endVertex) {
		return false
	}

	visitedVertices := make(map[T]bool)
	vertexQueue := []T{startVertex}
	visitedVertices[startVertex] = true

	for len(vertexQueue) > 0 {
		currentVertex := vertexQueue[0]
		vertexQueue = vertexQueue[1:]

		if currentVertex == endVertex {
			return true
		}

		for _, neighborVertex := range g.adjacencyList[currentVertex] {
			if !visitedVertices[neighborVertex] {
				visitedVertices[neighborVertex] = true
				vertexQueue = append(vertexQueue, neighborVertex)
			}
		}
	}

	return false
}
