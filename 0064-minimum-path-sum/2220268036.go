func minPathSum(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])
    memo := make([][]int, m)

    for row := range m {
        memo[row] = make([]int, n)
    }

    memo[0][0] = grid[0][0]

    for row := range m {
        for col := range n {
            if row == 0 && col == 0 {
                continue
            }

            up := math.MaxInt32
            left := math.MaxInt32

            if row > 0 {
                up = memo[row - 1][col]    
            }
            
            if col > 0 {
                left = memo[row][col - 1]
            }

            memo[row][col] = grid[row][col] + min(up, left)
        }
    }

    return memo[m - 1][n - 1]
} 
