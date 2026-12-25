func maxProfit(prices []int, fee int) int {
    n := len(prices)
    
    next := make([]int, 2)
    curr := make([]int, 2)
    
    for index := n - 1; index >=0; index-- {
        for buy := range 2 {
            if buy == 1 {
                take := -prices[index] + next[0]
                notTake := next[1]
                curr[buy] = max(take, notTake)
            } else {
                take := prices[index] + next[1] - fee
                notTake := next[0] 
                curr[buy] = max(take, notTake)
            }
        }

        next = curr
    }

    return next[1]
}
