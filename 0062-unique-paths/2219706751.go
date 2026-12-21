func uniquePaths(m int, n int) int {
    memo := make([][]int, m)

    for i := range m {
        memo[i] = make([]int, n)
    }

    for row := range m {
        for col := range n {
            if row == 0 && col == 0 {
                memo[row][col] = 1
                continue
            }

            up := 0
            left := 0

            if row > 0 {
                up = memo[row - 1][col]
            }

            if col > 0 {
                left = memo[row][col - 1]
            }

            memo[row][col] = up + left
        }
    }

    return memo[m - 1][n - 1]
}
