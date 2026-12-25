func maxProfit(k int, prices []int) int {
    n := len(prices)
    memo := make([][][]int, n)
    for row := range memo {
        memo[row] = make([][]int, 2)
        for col := range 2 {
            memo[row][col] = make([]int, k + 1)
            for z := range k + 1 {
                memo[row][col][z] = -1
            }
        }
    }

    return helper(prices, memo, n, 0, 1, k)
}

func helper(prices []int, memo [][][]int, length, index, buy, cap int) int {
    var profit int = 0

    if index == length || cap == 0 {
        return profit
    } 

    if memo[index][buy][cap] != -1 {
        return memo[index][buy][cap]
    }

    if buy == 1 {
        take := -prices[index] + helper(prices, memo, length, index + 1, 0, cap)
        notTake := helper(prices, memo, length, index + 1, 1, cap)
        profit = max(take, notTake)
    } else {
        take := prices[index] + helper(prices, memo, length, index + 1, 1, cap - 1)
        notTake := helper(prices, memo, length, index + 1, 0, cap)
        profit = max(take, notTake)
    }

    memo[index][buy][cap] = profit

    return memo[index][buy][cap]
}
