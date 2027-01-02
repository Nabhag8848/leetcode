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
    }

    memo[0][0] = 1
    if nums[0] <= s2 {
        memo[0][nums[0]] += 1
    }

    for index := 1; index < n; index++ {
        for t := 0; t <= s2; t++ {
            nottake :=  memo[index - 1][t]
            take := 0
            if nums[index] <= t {
                take = memo[index - 1][t - nums[index]]
            }

            memo[index][t] = take + nottake
        }
    }

    return memo[n - 1][s2]

}

