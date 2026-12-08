func shortestPathBinaryMatrix(grid [][]int) int {
    n := len(grid)

    if grid[0][0] == 1 || grid[n - 1][n - 1] == 1 {
        return -1
    }

    pq := NewPriorityQueue[*Pair](func (a, b *Pair) int {
        return cmp.Compare(a.dist, b.dist)
    })

    dist := make([][]int, n)

    for row := range dist {
        dist[row] = make([]int, n)
        for col := range dist[row] {
            dist[row][col] = math.MaxInt32
        }
    }

    dist[0][0] = 1
    
    pq.Push(&Pair{
        cell: Cell{
            row:0,
            col:0,
        },
        dist: 1,
    })

    for !pq.Empty() {
        top, _ := pq.Pop()
        row := top.cell.row
        col := top.cell.col
        dst := top.dist 

        if dst > dist[top.cell.row][top.cell.col] {
            continue
        }

        if row == n - 1 && col == n - 1 {
            dist[n - 1][n - 1] = dst
            continue
        }

        rows := []int{-1, -1, 0, +1, +1, +1, 0, -1}
        cols := []int{0, +1, +1, +1, 0, -1, -1, -1}

        for dir := range 8 {
            nextRow := row + rows[dir]
            nextCol := col + cols[dir]

            if nextRow < 0 || nextCol < 0 || nextRow >= n || nextCol >= n {
                continue
            }

            if grid[nextRow][nextCol] == 0 && dst + 1 < dist[nextRow][nextCol] {
                dist[nextRow][nextCol] = dst + 1
                pq.Push(&Pair{
                    cell: Cell{
                        row: nextRow,
                        col: nextCol,
                    },
                    dist: dst + 1,
                })
            }
        }
    }

    if dist[n-1][n-1] == math.MaxInt32 {
        return -1
    }

    return dist[n-1][n-1]
}

type Pair struct {
    dist int
    cell Cell
}

type Cell struct {
    row int
    col int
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
