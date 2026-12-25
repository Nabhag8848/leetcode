func canPartition(nums []int) bool {
    sum := 0
    for _, v := range nums {
        sum += v
    }
    if sum%2 == 1 {
        return false
    }

    k := sum / 2
    dp := make([]bool, k+1)
    dp[0] = true

    for _, num := range nums {
        for t := k; t >= num; t-- {
            dp[t] = dp[t] || dp[t-num]
        }
    }

    return dp[k]
}
