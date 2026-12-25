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

    memo := make([][]int, n)

    for row := range memo {
        memo[row] = make([]int, target + 1)
    }

    return helper(nums, memo, n - 1, target)
}

func helper(nums []int, memo [][]int, index, target int) bool {
    if index == 0 {
        return nums[index] == target
    }

    if target == 0 {
        return true
    }

    if memo[index][target] != 0 {
        if memo[index][target] == 1 {
            return true
        }

        return false
    }

    var take bool = false
    var nottake bool = false

    nottake = helper(nums, memo, index - 1, target)

    if target >= nums[index] {
        take = helper(nums, memo, index - 1, target - nums[index])
    }

    if take || nottake { // true
        memo[index][target] = 1
    } else { // false
        memo[index][target] = 2
    }

    return take || nottake
}
