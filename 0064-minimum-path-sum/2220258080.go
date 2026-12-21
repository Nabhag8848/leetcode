func minPathSum(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])
    memo := make([][]int, m)

    for row := range m {
        memo[row] = make([]int, n)
        for col := range n {
            memo[row][col] = -1
        }
    }

    return helper(grid, memo, m, n, 0, 0)
}

func helper(grid, memo [][]int, m, n, row, col int) int {
    if row == m - 1 && col == n - 1 {
        return grid[row][col]
    }

    if memo[row][col] != -1 {
        return memo[row][col]
    }

    down := math.MaxInt32
    right := math.MaxInt32

    if row < m - 1 {
        down = helper(grid, memo, m, n, row + 1, col)
    }

    if col < n - 1 {
        right = helper(grid, memo, m, n, row, col + 1)
    }

    memo[row][col] = grid[row][col] + min(down, right)

    return memo[row][col]
}  
