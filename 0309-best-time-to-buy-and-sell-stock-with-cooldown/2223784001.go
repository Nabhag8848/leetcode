func maxProfit(prices []int) int {
    n := len(prices)
    memo := make([][]int, n)
    for row := range memo {
        memo[row] = make([]int, 2)
        for col := range 2 {
            memo[row][col] = -1
        }
    }

    return helper(prices, memo, n, 0, 1)
}

func helper(prices []int, memo [][]int, length, index, buy int) int {
    var profit int = 0

    if index >= length {
        return profit
    } 

    if memo[index][buy] != -1 {
        return memo[index][buy]
    }

    if buy == 1 {
        take := -prices[index] + helper(prices, memo, length, index + 1, 0)
        notTake := helper(prices, memo, length, index + 1, 1)
        profit = max(take, notTake)
    } else {
        take := prices[index] + helper(prices, memo, length, index + 2, 1)
        notTake := helper(prices, memo, length, index + 1, 0)
        profit = max(take, notTake)
    }

    memo[index][buy] = profit

    return memo[index][buy] 
}
