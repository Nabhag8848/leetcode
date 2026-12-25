func maxProfit(prices []int) int {
    n := len(prices)
    prev := make([]int, 2) // row i+1
    next := make([]int, 2) // row i+2
    curr := make([]int, 2) // row i

    for index := n - 1; index >= 0; index-- {
        curr[1] = max(-prices[index]+prev[0], prev[1])
        curr[0] = max(prices[index]+next[1], prev[0])
        next, prev, curr = prev, curr, next
    }
    return prev[1]
}
