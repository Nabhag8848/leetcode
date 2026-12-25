func canPartition(nums []int) bool {
    sum := 0
    n := len(nums)

    for idx := range nums {
        sum += nums[idx]
    }

    if sum % 2 == 1 {
        return false
    }

    target := sum / 2

    memo := make([][]bool, n)
    visited := make([][]bool, n)

    for row := range memo {
        memo[row] = make([]bool, target + 1)
        visited[row] = make([]bool, target + 1)
    }

    return helper(nums, memo, visited, n - 1, target)
}

func helper(nums []int, memo, visited [][]bool, index, target int) bool {
    if index == 0 {
        return nums[index] == target
    }

    if target == 0 {
        return true
    }

    if visited[index][target] {
        return memo[index][target]
    }

    var take bool = false
    var nottake bool = false

    nottake = helper(nums, memo, visited, index - 1, target)

    if target >= nums[index] {
        take = helper(nums, memo, visited, index - 1, target - nums[index])
    }

    memo[index][target] = take || nottake
    visited[index][target] = true

    return memo[index][target]
}
