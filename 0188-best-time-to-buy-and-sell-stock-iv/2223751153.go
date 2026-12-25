func maxProfit(k int, prices []int) int {
    n := len(prices)
    memo := make([][][]int, n + 1)
    for row := range memo {
        memo[row] = make([][]int, 2)
        for col := range 2 {
            memo[row][col] = make([]int, k + 1)
        }
    }

    for index := n - 1; index >=0; index-- {
        for buy := range 2 {
            for cap := 1; cap <= k; cap++ {
                if buy == 1 {
                    take := -prices[index] + memo[index + 1][0][cap]
                    notTake := memo[index + 1][1][cap]
                    memo[index][buy][cap] = max(take, notTake)
                } else {
                    take := prices[index] + memo[index + 1][1][cap - 1]
                    notTake := memo[index + 1][0][cap]
                    memo[index][buy][cap] = max(take, notTake)
                }
            }
            
        }
    }

    return memo[0][1][k]
}
