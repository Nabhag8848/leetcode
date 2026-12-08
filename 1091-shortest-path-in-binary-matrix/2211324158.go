func shortestPathBinaryMatrix(grid [][]int) int {
    n := len(grid)

    if grid[0][0] == 1 || grid[n - 1][n - 1] == 1 {
        return -1
    }

    dq := NewDeque[*Pair]()

    dist := make([][]int, n)

    for row := range dist {
        dist[row] = make([]int, n)
        for col := range dist[row] {
            dist[row][col] = math.MaxInt32
        }
    }

    dist[0][0] = 1
    
    dq.PushBack(&Pair{
        cell: Cell{
            row:0,
            col:0,
        },
        dist: 1,
    })

    for !dq.Empty() {
        top := dq.PopFront()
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
                dq.PushBack(&Pair{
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

type Deque[T any] struct {
	data  []T
	head  int
	count int
}

func NewDeque[T any]() *Deque[T] {
	return &Deque[T]{
		data: make([]T, 4),
	}
}

func (d *Deque[T]) cap() int {
	return len(d.data)
}

func (d *Deque[T]) resize(newCap int) {
	newData := make([]T, newCap)
	for i := 0; i < d.count; i++ {
		newData[i] = d.data[(d.head+i)%d.cap()]
	}
	d.data = newData
	d.head = 0
}

func (d *Deque[T]) PushFront(value T) {
	if d.count == d.cap() {
		d.resize(d.cap() * 2)
	}
	d.head = (d.head - 1 + d.cap()) % d.cap()
	d.data[d.head] = value
	d.count++
}

func (d *Deque[T]) PushBack(value T) {
	if d.count == d.cap() {
		d.resize(d.cap() * 2)
	}
	d.data[(d.head+d.count)%d.cap()] = value
	d.count++
}

func (d *Deque[T]) PopFront() T {
	var zero T
	if d.Empty() {
		return zero
	}
	val := d.data[d.head]
	d.data[d.head] = zero
	d.head = (d.head + 1) % d.cap()
	d.count--
	return val
}

func (d *Deque[T]) PopBack() T {
	var zero T
	if d.Empty() {
		return zero
	}
	idx := (d.head + d.count - 1) % d.cap()
	val := d.data[idx]
	d.data[idx] = zero
	d.count--
	return val
}

func (d *Deque[T]) Front() T {
	var zero T
	if d.Empty() {
		return zero
	}
	return d.data[d.head]
}

func (d *Deque[T]) Back() T {
	var zero T
	if d.Empty() {
		return zero
	}
	return d.data[(d.head+d.count-1)%d.cap()]
}

func (d *Deque[T]) Size() int {
	return d.count
}

func (d *Deque[T]) Empty() bool {
	return d.count == 0
}
