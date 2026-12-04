func climbStairs(n int) int {
    dp := make([]int, n + 1)
    for i := range dp {
        dp[i] = -1
    }
    dp[0] = 1

    return helper(n, dp)
}

func helper(n int, dp []int) int {
    if dp[n] != -1 {
        return dp[n]
    }

    var left int
    var right int
    left = helper(n - 1, dp)
    if n > 1 {
        right = helper(n - 2, dp)
    }

    dp[n] = left + right
    return dp[n]
}

/*

                3
            2       1

        1      0

    0

*/
