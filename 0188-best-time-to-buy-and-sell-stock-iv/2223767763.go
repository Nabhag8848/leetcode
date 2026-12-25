func maxProfit(k int, prices []int) int {
    n := len(prices)
    k2 := k * 2
    memo := make([][]int, n + 1)
    for row := range memo {
        memo[row] = make([]int, k2 + 1)
    }

    for index := n - 1; index >= 0; index-- {
        for cap := 1; cap <= k2; cap++ {
            if cap % 2 == 0 {
                take := -prices[index] + memo[index + 1][cap - 1]
                notTake := memo[index + 1][cap]
                memo[index][cap] = max(take, notTake)
            } else {
                take := prices[index] + memo[index + 1][cap - 1]
                notTake := memo[index + 1][cap]
                memo[index][cap] = max(take, notTake)
            }
        }
            
    }

    return memo[0][k2]
}
