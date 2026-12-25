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
    t := 10100

    prev := make([]bool, t + 1)
    curr := make([]bool, t + 1)

    prev[0] = true
    curr[0] = true
    prev[nums[0]] = true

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
