func minimumDifference(nums []int) int {
    n := len(nums) / 2
    total := 0
    for _, v := range nums {
        total += v
    }

    // left[c] = all sums using exactly c numbers from the left half
    left := make([][]int, n+1)
    right := make([][]int, n+1)
    collect(nums[:n], 0, 0, 0, left)
    collect(nums[n:], 0, 0, 0, right)

    best := math.MaxInt
    for count := 0; count <= n; count++ {
        L, R := left[count], right[n-count]
        sort.Ints(L)
        sort.Ints(R)

        i, j := 0, len(R)-1 // smallest left, largest right
        for i < len(L) && j >= 0 {
            diff := total - 2*(L[i]+R[j])
            if diff >= 0 { // too small (or exact)
                best = min(best, diff)
                i++
            } else { // too big
                best = min(best, -diff)
                j--
            }
        }
    }
    return best
}

func collect(arr []int, index, count, sum int, result [][]int) {
    if index == len(arr) {
        result[count] = append(result[count], sum)
        return
    }
    collect(arr, index+1, count, sum, result)              // not take
    collect(arr, index+1, count+1, sum+arr[index], result) // take
}
