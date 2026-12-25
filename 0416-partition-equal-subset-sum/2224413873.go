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

    prev := make([]bool, k + 1)
    curr := make([]bool, k + 1)

    prev[0] = true
    curr[0] = true
    if nums[0] <= k {
        prev[nums[0]] = true
    }

    for index := 1; index < n; index++ {
        for target := 1; target <= k; target++ {
            var take bool = false
            var nottake bool = false

            nottake =  prev[target]
            if target >= nums[index] {
                take = prev[target - nums[index]]
            }

            curr[target] = nottake || take
        }

        copy(prev, curr)
    }

    return curr[k]
}
