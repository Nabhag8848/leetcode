func maxProfit(prices []int, fee int) int {
    n := len(prices)
    memo := make([][]int, n + 1)
    for row := range memo {
        memo[row] = make([]int, 2)
        for col := range 2 {
            memo[row][col] = -1
        }
    }

    memo[n][0] = 0
    memo[n][1] = 0

    for index := n - 1; index >=0; index-- {
        for buy := range 2 {
            if buy == 1 {
                take := -prices[index] + memo[index + 1][0]
                notTake := memo[index + 1][1]
                memo[index][buy] = max(take, notTake)
            } else {
                take := prices[index] + memo[index + 1][1] - fee
                notTake := memo[index + 1][0] 
                memo[index][buy] = max(take, notTake)
            }
        }
    }

    return memo[0][1]
}
