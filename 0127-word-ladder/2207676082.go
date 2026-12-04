func ladderLength(beginWord string, endWord string, wordList []string) int {
    set := make(map[string]struct{})

    for _, word := range wordList {
        set[word]=struct{}{}
    }

    dq := NewDeque[*Pair]()
    dq.PushBack(&Pair{
        word: beginWord,
        dist: 1,
    })

    delete(set, beginWord)

    for !dq.Empty() {
        top := dq.PopFront()
        dist := top.dist
        word := top.word

        if word == endWord {
            return dist
        }
        
        wd := []byte(word)

        for idx := range len(word) {
            original := wd[idx]

            for ch := byte('a'); ch <= byte('z'); ch++ {
                wd[idx] = ch
                nextWord := string(wd)
                if _, exist := set[nextWord]; exist {
                    dq.PushBack(&Pair{
                        word: nextWord,
                        dist: dist + 1,
                    })
                    delete(set, nextWord)
                }
            }

            wd[idx] = original
        }

    }

    return 0
}

type Pair struct {
    word string
    dist int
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
