func maxProfit(prices []int) int {
    n := len(prices)
    
    memo := make([]int, 2)

    for index := n - 1; index >=0; index-- {
        temp := make([]int, 2)
        for buy := range 2 {
            if buy == 1 {
                take := -prices[index] + memo[0]
                notTake := memo[1]
                temp[buy] = max(take, notTake)
            } else {
                take := prices[index] + memo[1]
                notTake := memo[0] 
                temp[buy] = max(take, notTake)
            }
        }

        memo = temp
    }

    return memo[1]
}
