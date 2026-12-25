func maxProfit(k int, prices []int) int {
    n := len(prices)
    k2 := k * 2
    memo := make([][]int, n)
    for row := range memo {
        memo[row] = make([]int, k2 + 1)
        for col := range k2 + 1 {
            memo[row][col] = -1
        }
    }

    return helper(prices, memo, n, 0, k2)
}

func helper(prices []int, memo [][]int, length, index, transaction int) int {
    var profit int = 0

    if index == length || transaction == 0 {
        return profit
    } 

    if memo[index][transaction] != -1 {
        return memo[index][transaction]
    }

    if transaction % 2 == 0 {
        take := -prices[index] + helper(prices, memo, length, index + 1, transaction - 1)
        notTake := helper(prices, memo, length, index + 1, transaction)
        profit = max(take, notTake)
    } else {
        take := prices[index] + helper(prices, memo, length, index + 1, transaction - 1)
        notTake := helper(prices, memo, length, index + 1, transaction)
        profit = max(take, notTake)
    }

    memo[index][transaction] = profit

    return memo[index][transaction]
}
