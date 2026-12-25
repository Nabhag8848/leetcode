func maxProfit(prices []int, fee int) int {
    n := len(prices)
    memo := make([][]int, n)
    for row := range memo {
        memo[row] = make([]int, 2)
        for col := range 2 {
            memo[row][col] = -1
        }
    }

    return helper(prices, memo, n, 0, 1, fee)
}

func helper(prices []int, memo [][]int, length, index, buy, fee int) int {
    var profit int = 0

    if index == length {
        return profit
    } 

    if memo[index][buy] != -1 {
        return memo[index][buy]
    }

    if buy == 1 {
        take := -prices[index] + helper(prices, memo, length, index + 1, 0, fee)
        notTake := helper(prices, memo, length, index + 1, 1, fee)
        profit = max(take, notTake)
    } else {
        take := prices[index] + helper(prices, memo, length, index + 1, 1, fee) - fee
        notTake := helper(prices, memo, length, index + 1, 0, fee)
        profit = max(take, notTake)
    }

    memo[index][buy] = profit

    return memo[index][buy] 
}
