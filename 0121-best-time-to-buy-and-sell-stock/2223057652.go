func maxProfit(prices []int) int {
    profit := 0
    mini := prices[0]

    for i := range prices {
        cost := prices[i] - mini
        profit = max(profit, cost)
        mini = min(mini, prices[i])
    }

    return profit
}
