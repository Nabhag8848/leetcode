func maxProfit(k int, prices []int) int {
    n := len(prices)
    prev := make([][]int, 2)
    curr := make([][]int, 2)

    for row := range 2 {
        prev[row] = make([]int, k + 1)
        curr[row] = make([]int, k + 1)
    }

    for index := n - 1; index >=0; index-- {
        for buy := range 2 {
            for cap := 1; cap <= k; cap++ {
                if buy == 1 {
                    take := -prices[index] + prev[0][cap]
                    notTake := prev[1][cap]
                    curr[buy][cap] = max(take, notTake)
                } else {
                    take := prices[index] + prev[1][cap - 1]
                    notTake := prev[0][cap]
                    curr[buy][cap] = max(take, notTake)
                }
            }
        }

        prev = curr
    }

    return curr[1][k]
}
