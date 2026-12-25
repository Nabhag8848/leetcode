func canPartition(nums []int) bool {
    sum := 0
    n := len(nums)

    for idx := range nums {
        sum += nums[idx]
    }

    if sum % 2 == 1 {
        return false
    }

    k := sum / 2
    t := 10100

    memo := make([][]bool, n)

    for row := range memo {
        memo[row] = make([]bool, t + 1)
    }

    for row := range n {
        memo[row][0] = true
    }

    memo[0][nums[0]] = true

    for index := 1; index < n; index++ {
        for target := 1; target <= k; target++ {
            var take bool = false
            var nottake bool = false

            nottake =  memo[index - 1][target]
            if target >= nums[index] {
                take = memo[index - 1][target - nums[index]]
            }

            memo[index][target] = nottake || take
        }
    }

    return memo[n - 1][k]
}
