func findLadders(beginWord string, endWord string, wordList []string) [][]string {
    set := make(map[string]bool)

    for _, word := range wordList {
        set[word]=true
    }

    if _, exists := set[endWord]; !exists {
        return [][]string{}
    }

    dq := NewDeque[string]()
    dq.PushBack(beginWord)

    parents := make(map[string][]string)    
    found := false

    for !dq.Empty() && !found {
        size := dq.Size()
        used := make(map[string]struct{})
        
        for size > 0 {
            word := dq.PopFront()
            chars := []byte(word)

            if word == endWord {
                found = true
            } else {
                for idx := range len(word) {
                    original := chars[idx]
                    for ch := byte('a'); ch <= byte('z'); ch++ {
                        chars[idx] = ch
                        next := string(chars)

                        if can_visit, exist := set[next]; can_visit && exist {
                            if _, is_used := used[next]; !is_used {
                                used[next] = struct{}{}
                                dq.PushBack(next)
                            }

                            parents[next] = append(parents[next], word)
                        }
                    }
                    chars[idx] = original
                }
            }

            size--
        }

        if !found {
            for word := range used {
                set[word] = false
            }
        }
        
    }

    result := make([][]string, 0)
    var dfs func (word string, path []string)

    dfs = func (word string, path []string) {
        if word == beginWord {
            res := make([]string, len(path))
            copy(res, path)
            slices.Reverse(res)
            result = append(result, res)
            return
        }

        for _, child := range parents[word] {
            dfs(child, append(path, child))
        }
    }

    dfs(endWord, []string{endWord})
    return result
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
