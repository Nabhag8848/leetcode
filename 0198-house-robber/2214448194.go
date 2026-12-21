func rob(nums []int) int {
    dp := make([]int, len(nums))

    for i := range dp {
        dp[i] = -1
    }

    return helper(nums, len(nums) - 1, dp)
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
