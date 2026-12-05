func networkDelayTime(times [][]int, n int, k int) int {
    pq := NewPriorityQueue[*Node](func (a, b *Node) int {
        if a.dist != b.dist {
            return cmp.Compare(a.dist, b.dist)
        }

        return cmp.Compare(a.node, b.node)
    })

    g := NewGraph(times)
    src := &Node{
        node: k, 
        dist: 0,
    }
    pq.Push(src)

    dist := make([]int, n + 1)
    for idx := range dist {
        dist[idx] = -1
    }

    dist[k] = 0

    for !pq.Empty() {
        top, _ := pq.Pop()
        node := top.node
        prevdst := top.dist

        for _, comp := range g.adj[node] {
            dst := comp.node
            wt := comp.weight

            if dist[dst] == -1 {
                dist[dst] = prevdst + wt
                pq.Push(&Node{
                    node: dst,
                    dist: prevdst + wt,
                })
            } else if prevdst + wt < dist[dst] {
                dist[dst] = prevdst + wt
                pq.Push(&Node{
                    node: dst,
                    dist: prevdst + wt,
                })
            }
        }
    }
    res := math.MinInt

    for i := 1; i <= n; i++ {
        if dist[i] == -1 {
            return -1
        }

        res = max(res,dist[i])
    }

    return res
}

type Pair struct {
    node int 
    weight int
}

type Node struct {
    dist int
    node int
}

type Graph struct{
    adj map[int][]Pair
}

func NewGraph(grid [][]int) *Graph {
    adj := make(map[int][]Pair)

    for _, comp := range grid {
        u := comp[0]
        v := comp[1]
        w := comp[2]

        if _,exist := adj[u]; !exist {
            adj[u] = make([]Pair, 0)
        } 

        adj[u] = append(adj[u], Pair{
            node: v, 
            weight: w, 
        })
    }

    return &Graph{
        adj: adj,
    }
}

type Comparator[T any] func(a, b T) int

type Heap[T any] struct {
	data       []T
	comparator Comparator[T]
}

func NewHeap[T any](comparator Comparator[T]) *Heap[T] {
	return &Heap[T]{
		data:       make([]T, 0),
		comparator: comparator,
	}
}

func (h *Heap[T]) Size() int {
	return len(h.data)
}

func (h *Heap[T]) Empty() bool {
	return h.Size() == 0
}

func (h *Heap[T]) Peek() (T, bool) {
	if h.Empty() {
		var zero T
		return zero, false
	}

	return h.data[0], true
}

func (h *Heap[T]) parent(index int) (int, bool) {
	if index <= 0 || index >= h.Size() {
		return -1, false
	}

	return (index - 1) / 2, true
}

func (h *Heap[T]) leftChild(index int) (int, bool) {
	child := 2*index + 1

	if index < 0 || child >= h.Size() {
		return -1, false
	}

	return child, true
}

func (h *Heap[T]) rightChild(index int) (int, bool) {
	child := 2*index + 2

	if index < 0 || child >= h.Size() {
		return -1, false
	}

	return child, true
}

func (h *Heap[T]) Push(value T) {
	h.data = append(h.data, value)
	h.upHeap(h.Size() - 1)
}

func (h *Heap[T]) upHeap(index int) {
	parent, exists := h.parent(index)

	if !exists ||
		h.comparator(h.data[index], h.data[parent]) >= 0 {
		return
	}

	h.data[index], h.data[parent] =
		h.data[parent], h.data[index]

	h.upHeap(parent)
}

func (h *Heap[T]) Pop() (T, bool) {
	if h.Empty() {
		var zero T
		return zero, false
	}

	result := h.data[0]
	last := h.Size() - 1

	h.data[0] = h.data[last]
	h.data = h.data[:last]

	if !h.Empty() {
		h.downHeap(0)
	}

	return result, true
}

func (h *Heap[T]) downHeap(index int) {
	best := index

	left, hasLeft := h.leftChild(index)
	if hasLeft &&
		h.comparator(h.data[left], h.data[best]) < 0 {
		best = left
	}

	right, hasRight := h.rightChild(index)
	if hasRight &&
		h.comparator(h.data[right], h.data[best]) < 0 {
		best = right
	}

	if best == index {
		return
	}

	h.data[index], h.data[best] =
		h.data[best], h.data[index]

	h.downHeap(best)
}


type PriorityQueue[T any] struct {
	heap *Heap[T]
}

func NewPriorityQueue[T any](
	comparator Comparator[T],
) *PriorityQueue[T] {
	return &PriorityQueue[T]{
		heap: NewHeap(comparator),
	}
}

func NewOrderedPriorityQueue[T cmp.Ordered]() *PriorityQueue[T] {
	return NewPriorityQueue(func(a, b T) int {
		return cmp.Compare(a, b)
	})
}

func (pq *PriorityQueue[T]) Push(value T) {
	pq.heap.Push(value)
}

func (pq *PriorityQueue[T]) Pop() (T, bool) {
	return pq.heap.Pop()
}

func (pq *PriorityQueue[T]) Peek() (T, bool) {
	return pq.heap.Peek()
}

func (pq *PriorityQueue[T]) Size() int {
	return pq.heap.Size()
}

func (pq *PriorityQueue[T]) Empty() bool {
	return pq.heap.Empty()
}
