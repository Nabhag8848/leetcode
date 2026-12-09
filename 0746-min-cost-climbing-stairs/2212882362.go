func minCostClimbingStairs(cost []int) int {
    n := len(cost)
    dp := make([]int, n + 1)

    for i := range dp {
        dp[i] = -1
    }

    first := cost[0] + helper(cost, 0, dp, n)
    second := cost[1] + helper(cost, 1, dp, n)

    return min(first, second)
}

func helper(cost []int, index int, dp []int, n int) int {
    if index >= n - 1 {
        return 0
    }

    if dp[index] != -1 {
        return dp[index]
    }

    var left int = math.MaxInt32
    var right int = math.MaxInt32
    
    left = helper(cost, index + 1, dp, n) + cost[index + 1]

    if index + 2 < n {
        right = helper(cost, index + 2, dp, n) + cost[index + 2]
    } else {
        right = 0
    }

    dp[index] = min(left, right)

    return dp[index]
}
