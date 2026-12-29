func minimumDifference(nums []int) int {
    n := len(nums) / 2
    total := 0
    for _, v := range nums {
        total += v
    }

    left := make(map[int][]int, n+1)  // count -> sums
    right := make(map[int][]int, n+1)
    collect(nums[:n], 0, 0, 0, left)
    collect(nums[n:], 0, 0, 0, right)

    best := math.MaxInt
    for count := 0; count <= n; count++ {
        L, R := left[count], right[n-count]
        sort.Ints(L)
        sort.Ints(R)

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

func collect(arr []int, index, count, sum int, result map[int][]int) {
    if index == len(arr) {
        result[count] = append(result[count], sum)
        return
    }
    collect(arr, index+1, count, sum, result)              // not take
    collect(arr, index+1, count+1, sum+arr[index], result) // take
}
