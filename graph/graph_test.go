package graph

import "testing"

func TestNewGraph(t *testing.T) {
	intGraph := New[int]()

	if intGraph.VertexCount() != 0 {
		t.Errorf("expected 0 vertices, got %d", intGraph.VertexCount())
	}
}

func TestAddVertex(t *testing.T) {
	intGraph := New[int]()

	intGraph.AddVertex(1)
	intGraph.AddVertex(2)

	if intGraph.VertexCount() != 2 {
		t.Errorf("expected 2 vertices, got %d", intGraph.VertexCount())
	}

	// Adding duplicate vertex should not increase count
	intGraph.AddVertex(1)
	if intGraph.VertexCount() != 2 {
		t.Errorf("expected 2 vertices after duplicate add, got %d", intGraph.VertexCount())
	}
}

func TestAddEdge(t *testing.T) {
	intGraph := New[int]()

	intGraph.AddEdge(1, 2)

	// Both vertices should exist after adding an edge
	if !intGraph.HasVertex(1) {
		t.Error("expected vertex 1 to exist")
	}
	if !intGraph.HasVertex(2) {
		t.Error("expected vertex 2 to exist")
	}

	// Both vertices should be neighbors of each other (undirected)
	neighborsOfOne := intGraph.Neighbors(1)
	if len(neighborsOfOne) != 1 {
		t.Errorf("expected 1 neighbor for vertex 1, got %d", len(neighborsOfOne))
	}

	neighborsOfTwo := intGraph.Neighbors(2)
	if len(neighborsOfTwo) != 1 {
		t.Errorf("expected 1 neighbor for vertex 2, got %d", len(neighborsOfTwo))
	}
}

func TestBFS(t *testing.T) {
	// Build a simple graph:
	//   1 -- 2 -- 4
	//   |    |
	//   3 -- 5
	intGraph := New[int]()
	intGraph.AddEdge(1, 2)
	intGraph.AddEdge(1, 3)
	intGraph.AddEdge(2, 4)
	intGraph.AddEdge(2, 5)
	intGraph.AddEdge(3, 5)

	visitOrder := intGraph.BFS(1)

	// BFS from vertex 1 should visit all 5 vertices
	if len(visitOrder) != 5 {
		t.Errorf("expected 5 visited vertices, got %d", len(visitOrder))
	}

	// First vertex visited should be the start vertex
	if visitOrder[0] != 1 {
		t.Errorf("expected first visited vertex to be 1, got %d", visitOrder[0])
	}

	// Verify all vertices are visited exactly once
	visitedSet := make(map[int]bool)
	for _, vertex := range visitOrder {
		if visitedSet[vertex] {
			t.Errorf("vertex %d visited more than once", vertex)
		}
		visitedSet[vertex] = true
	}
}

func TestBFSNonExistentVertex(t *testing.T) {
	intGraph := New[int]()
	intGraph.AddVertex(1)

	visitOrder := intGraph.BFS(99)

	if visitOrder != nil {
		t.Errorf("expected nil for BFS on non-existent vertex, got %v", visitOrder)
	}
}

func TestDFS(t *testing.T) {
	// Build the same graph as BFS test
	intGraph := New[int]()
	intGraph.AddEdge(1, 2)
	intGraph.AddEdge(1, 3)
	intGraph.AddEdge(2, 4)
	intGraph.AddEdge(2, 5)
	intGraph.AddEdge(3, 5)

	visitOrder := intGraph.DFS(1)

	// DFS from vertex 1 should visit all 5 vertices
	if len(visitOrder) != 5 {
		t.Errorf("expected 5 visited vertices, got %d", len(visitOrder))
	}

	// First vertex visited should be the start vertex
	if visitOrder[0] != 1 {
		t.Errorf("expected first visited vertex to be 1, got %d", visitOrder[0])
	}

	// Verify all vertices are visited exactly once
	visitedSet := make(map[int]bool)
	for _, vertex := range visitOrder {
		if visitedSet[vertex] {
			t.Errorf("vertex %d visited more than once", vertex)
		}
		visitedSet[vertex] = true
	}
}

func TestHasPath(t *testing.T) {
	// Build two disconnected components: {1,2,3} and {4,5}
	intGraph := New[int]()
	intGraph.AddEdge(1, 2)
	intGraph.AddEdge(2, 3)
	intGraph.AddEdge(4, 5)

	// Path exists within the same component
	if !intGraph.HasPath(1, 3) {
		t.Error("expected path from 1 to 3")
	}

	// No path between disconnected components
	if intGraph.HasPath(1, 5) {
		t.Error("expected no path from 1 to 5")
	}

	// Path from vertex to itself
	if !intGraph.HasPath(1, 1) {
		t.Error("expected path from vertex to itself")
	}

	// Path to non-existent vertex
	if intGraph.HasPath(1, 99) {
		t.Error("expected no path to non-existent vertex")
	}
}

func TestStringGraph(t *testing.T) {
	// Verify graph works with string vertices
	stringGraph := New[string]()

	stringGraph.AddEdge("A", "B")
	stringGraph.AddEdge("B", "C")

	if !stringGraph.HasPath("A", "C") {
		t.Error("expected path from A to C")
	}

	visitOrder := stringGraph.BFS("A")
	if len(visitOrder) != 3 {
		t.Errorf("expected 3 visited vertices, got %d", len(visitOrder))
	}
}
