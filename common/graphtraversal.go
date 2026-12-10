package common

import (
	"math"
)

type state[V Ordered, W Number] struct {
	vertex V
	path   []V
}

func (g graph[V, W]) DFS(v1, v2 V) []V {
	stk := NewStack[state[V, W]]()

	vis := make(map[V]bool)

	var path []V
	stk.Push(state[V, W]{vertex: v1, path: []V{}})

	min := math.MaxInt32

	for stk.Any() {
		cur := stk.Pop()

		if _, ok := vis[cur.vertex]; ok {
			continue
		}
		vis[cur.vertex] = true

		if len(cur.path) < min && cur.vertex == v2 {
			path = cur.path
			min = len(cur.path)
			break
		}

		for _, n := range g.Neighbors(cur.vertex) {
			stk.Push(state[V, W]{vertex: n, path: append(cur.path, n)})
		}
	}

	return path
}

func (g graph[V, W]) BFS(v1, v2 V) []V {
	queue := NewQueue[state[V, W], W]()
	vis := make(map[V]bool)

	queue.Enqueue(state[V, W]{vertex: v1, path: []V{}})
	var path []V

	min := math.MaxInt32

	for queue.Any() {
		cur := queue.Dequeue()

		if _, ok := vis[cur.vertex]; ok {
			continue
		}
		vis[cur.vertex] = true

		if len(cur.path) < min && cur.vertex == v2 {
			path = cur.path
			min = len(cur.path)
			break
		}

		for _, n := range g.Neighbors(cur.vertex) {
			queue.Enqueue(state[V, W]{vertex: n, path: append(cur.path, n)})
		}

	}
	return path
}

func (g *graph[V, W]) AStar(v1, v2 V, h func(e Edge[V, W]) W) []V {
	// queue := NewPriorityQueue[edgestate[V, W], W](func(s edgestate[V, W]) W {
	// 	return h(s.edge)
	// })

	// gscore := make(map[V]W)
	// cameFrom := make(map[V]V)
	// for _, edge := range g.originsFrom(v1) {
	// 	queue.Enqueue(edgestate[V, W]{edge: edge, total: edge.GetWeight()})
	// }

	return nil
}

func getMoves[V Ordered, W Number](g graph[V, W], from V) []Edge[V, W] {
	mvs := []Edge[V, W]{}
	for _, e := range g.GetEdgesFrom(from) {
		mvs = append(mvs, e)
	}
	return mvs
}
