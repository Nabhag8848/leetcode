func maxProfit(k int, prices []int) int {
    n := len(prices)
    k2 := k * 2
    next := make([]int, k2 + 1)
    curr := make([]int, k2 + 1)

    for index := n - 1; index >= 0; index-- {
        for cap := 1; cap <= k2; cap++ {
            if cap % 2 == 0 {
                take := -prices[index] + next[cap - 1]
                notTake := next[cap]
                curr[cap] = max(take, notTake)
            } else {
                take := prices[index] + next[cap - 1]
                notTake := next[cap]
                curr[cap] = max(take, notTake)
            }
        }

        next = curr  
    }

    return next[k2]
}
