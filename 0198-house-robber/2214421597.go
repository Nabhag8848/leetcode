func rob(nums []int) int {
    n := len(nums)

    if n == 1 {
        return nums[0]
    }

    dp := make([]int, n)
    
    for i := range dp {
        dp[i] = -1
    }

    first := helper(nums, 0, dp)
    fmt.Println(dp)
    second := helper(nums, 1, dp)

    return max(first, second)
}

func helper(nums []int, index int, dp []int) int {
    var maxi int = nums[index]
    var left int
    var right int

    if dp[index] != -1 {
        return dp[index]
    }

    if index + 2 < len(nums) {
        left = helper(nums,index + 2, dp)
    }

    if index + 3 < len(nums) {
        right = helper(nums, index + 3, dp)
    }

    result := maxi + max(left, right)
    if dp[index] < result {
        dp[index] = result
    }

    return dp[index]
}

/*
    2,7,9,3,1
*/
