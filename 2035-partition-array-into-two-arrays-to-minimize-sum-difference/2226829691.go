func minimumDifference(nums []int) int {
    n := len(nums) / 2
    total := 0
    for _, v := range nums {
        total += v
    }

    left := sortedSums(nums[:n])
    right := sortedSums(nums[n:])

    best := math.MaxInt
    for count := 0; count <= n/2; count++ { // half the counts is enough
        L, R := left[count], right[n-count]
        i, j := 0, len(R)-1
        for i < len(L) && j >= 0 {
            diff := total - 2*(L[i]+R[j])
            if diff >= 0 {
                best = min(best, diff)
                i++
            } else {
                best = min(best, -diff)
                j--
            }
        }
    }
    return best
}

func sortedSums(arr []int) [][]int {
    sums := make([][]int, len(arr)+1)
    sums[0] = []int{0}
    for i, x := range arr {
        for c := i + 1; c >= 1; c-- { // high to low, so x is used only once
            sums[c] = merge(sums[c], sums[c-1], x)
        }
    }
    return sums
}

// merges a with (b + x); both are sorted
func merge(a, b []int, x int) []int {
    out := make([]int, 0, len(a)+len(b))
    i, j := 0, 0
    for i < len(a) && j < len(b) {
        if a[i] <= b[j]+x {
            out = append(out, a[i])
            i++
        } else {
            out = append(out, b[j]+x)
            j++
        }
    }
    out = append(out, a[i:]...)
    for ; j < len(b); j++ {
        out = append(out, b[j]+x)
    }
    return out
}
