func shortestAlternatingPaths(n int, redEdges [][]int, blueEdges [][]int) []int {
    graph := NewGraph()

    for _, edges := range redEdges {
        graph.AddEdge(edges[0], edges[1], 0)
    }

    for _, edges := range blueEdges {
        graph.AddEdge(edges[0], edges[1], 1)
    }

    result := make([]int, n)

    for i := range result {
        result[i] = -1
    }

    visited := make([][]bool, n)

    for i := range visited {
        visited[i] = make([]bool, 2)
    }

    visited[0][0] = true
    visited[0][1] = true

    dq := NewDeque[Dist]()
    node := Dist{
        pair: pair{
            node: 0, 
            color: -1,
        },
        dist: 0,
    }


    dq.PushBack(node)
    result[0] = node.dist

    for !dq.Empty() {
        top := dq.PopFront()
        u := top.pair.node
        prevColor := top.pair.color
        dist := top.dist

        for _, edges := range graph.adj[u] {
            v := edges.node
            color := edges.color

            if prevColor != color && !visited[v][color] {
                visited[v][color] = true

                if result[v] == -1 || dist+1 < result[v] {
                    result[v] = dist + 1
                }

                dq.PushBack(Dist{
                    pair: pair{
                        node: v,
                        color: color,
                    },
                    dist: dist + 1,
                })
            }
        }
    }
    
    return result
}

type Dist struct {
    pair
    dist int
}

type pair struct {
    node int
    color int
}

type Graph struct {
    adj map[int][]pair
}

func NewGraph() *Graph {
    return &Graph{
        adj: make(map[int][]pair),
    }
}

func (g *Graph) AddEdge(u int, v int, color int) {
    if _, ok := g.adj[u]; !ok {
        g.adj[u] = []pair{}
    }

    g.adj[u]= append(g.adj[u], pair{
        node: v, 
        color: color,
    })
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
