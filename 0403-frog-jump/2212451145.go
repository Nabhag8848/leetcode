
func canCross(stones []int) bool {
    if len(stones) == 1 {
        return true
    }

    if stones[1] != 1 {
        return false
    }

    dp := make([][]int, len(stones))

    for i := range dp {
        dp[i] = make([]int, len(stones)+1)
    }

    return helper(stones, 1, 1, len(stones)-1, dp)
}

func helper(stones []int, steps int, index int, target int, dp [][]int) bool {
    if index == target {
        return true
    }

    if dp[index][steps] != 0 {
        return dp[index][steps] == 1
    }

    var result bool = false

    for idx := index + 1; idx <= target; idx++ {
        k_minus := steps - 1
        k := steps
        k_plus := steps + 1
        diff := stones[idx] - stones[index]

        if diff > k_plus {
            break
        }

        if diff == k_minus {
            result = helper(stones, k_minus, idx, target, dp)
        } else if diff == k {
            result = helper(stones, k, idx, target, dp)
        } else if diff == k_plus {
            result = helper(stones, k_plus, idx, target, dp)
        }

        if result {
            dp[index][steps] = 1
            return true
        }
    }

    dp[index][steps] = -1

    return false
}
