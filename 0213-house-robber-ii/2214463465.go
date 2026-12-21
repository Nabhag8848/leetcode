func rob(nums []int) int {
    if len(nums) == 1 {
        return nums[0]
    }

    dp := make([]int, len(nums))
    dp1 := make([]int, len(nums))

    for i := range dp {
        dp[i] = -1
        dp1[i] = -1
    }

    first := nums[:len(nums) - 1]
    second := nums[1:]

    return max(helper(first, len(first) - 1, dp), helper(second, len(second) - 1, dp1))
}

func helper(nums []int, index int, dp []int) int {
    if index == 0 {
        return nums[index]
    }

    if index < 0 {
        return 0
    }

    if dp[index] != -1 {
        return dp[index]
    }

    pick := nums[index] + helper(nums, index - 2, dp)
    notPick := 0 + helper(nums, index - 1, dp)

    dp[index] = max(pick, notPick)

    return dp[index]
}
