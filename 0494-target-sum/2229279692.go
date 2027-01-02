func findTargetSumWays(nums []int, target int) int {
    n := len(nums)
    sum := 0
    
    for _, num := range nums {
        sum += num
    }
    diff := sum - target

    if diff < 0 || diff % 2 != 0 {
        return 0
    }

    s2 := diff / 2

    memo := make([][]int, n)
    for row := range memo {
        memo[row] = make([]int, s2 + 1)
        for col := range s2 + 1 {
            memo[row][col] = -1
        }
    }

    return helper(nums, memo, s2, n - 1)
}

func helper(nums []int, memo [][]int, target, index int) int {
    if index == 0 {
        if nums[index] == 0 && target == 0 {
            return 2
        }

        if target == nums[index] || target == 0 {
            return 1
        }

        return 0
    }

    if memo[index][target] != -1 {
        return memo[index][target]
    }


    nottake := helper(nums, memo, target, index - 1)
    take := 0
    if nums[index] <= target {
        take = helper(nums, memo, target - nums[index], index - 1)
    }

    memo[index][target] = take + nottake

    return memo[index][target]
}
