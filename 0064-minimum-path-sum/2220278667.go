func minPathSum(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])
    memo := make([]int, n)

    for row := range m {
        temp := make([]int, n)
        for col := range n {
            if row == 0 && col == 0 {
                temp[col] = grid[row][col]
                continue
            }
            
            up := math.MaxInt32
            left := math.MaxInt32

            if row > 0 {
                up = memo[col]
            }
            
            if col > 0 {
                left = temp[col - 1]
            }

            temp[col] = grid[row][col] + min(up, left)
        }

        memo = temp
    }

    return memo[n - 1]
} 
