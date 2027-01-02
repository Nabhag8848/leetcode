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

    prev := make([]int, s2 + 1)
    curr := make([]int, s2 + 1)

    prev[0] = 1
    if nums[0] <= s2 {
        prev[nums[0]] += 1
    }

    for index := 1; index < n; index++ {
        for t := 0; t <= s2; t++ {
            nottake :=  prev[t]
            take := 0
            if nums[index] <= t {
                take = prev[t - nums[index]]
            }

            curr[t] = take + nottake
        }

        copy(prev, curr)
    }

    return prev[s2]

}

