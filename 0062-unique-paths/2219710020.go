func uniquePaths(m int, n int) int {
    memo := make([]int, n)
    for i := range memo {
        memo[i] = 1
    }

    for row := range m {
        if row == 0 {
            continue
        }

        temp := make([]int, n)
        for col := range n {
            up := 0
            left := 0

            if row > 0 {
                up = memo[col]
            }

            if col > 0 {
                left = temp[col - 1]
            }

            temp[col] = up + left
        }
        
        memo = temp
    }

    return memo[n - 1]
}
