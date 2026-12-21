func uniquePathsWithObstacles(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])

    if grid[m - 1][n - 1] == 1 || grid[0][0] == 1 {
        return 0
    }

    memo := make([][]int, m)
    for row := range m {
        memo[row] = make([]int, n)
        for col := range n {
            memo[row][col] = -1
        }
    }

    return helper(grid, m, n, 0, 0, memo)
}

func helper(grid [][]int, m int, n int, row int, col int, memo [][]int) int {
    if row == m - 1 && col == n - 1 {
        return 1
    }   

    if memo[row][col] != -1 {
        return memo[row][col]
    }

    var count int

    if row < m - 1 && grid[row + 1][col] == 0 {
        count += helper(grid, m, n, row + 1, col, memo)
    }

    if col < n - 1 && grid[row][col + 1] == 0 {
        count += helper(grid, m, n, row, col + 1, memo)
    }

    memo[row][col] = count
    return count
}
