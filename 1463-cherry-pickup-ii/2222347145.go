func cherryPickup(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])

    memo := make([][][]int, m)
    for row := range m {
        memo[row] = make([][]int, n)
        for col := range n {
            memo[row][col] = make([]int, n)
            for z := range n {
                memo[row][col][z] = -1
            }
        }
    }

    return helper(grid, memo, m, n, 0, 0, n - 1)
}

func helper(grid [][]int, memo [][][]int, rows, cols, row, col1, col2 int) int {
    if row == rows - 1 {
        if col1 == col2 {
            return grid[row][col1]
        }

        return grid[row][col1] + grid[row][col2]
    }

    if memo[row][col1][col2] != -1 {
        return memo[row][col1][col2]
    }

    directions := []int{-1, 0, +1}
    var maxi int = 0

    for dir1 := range directions {
        for dir2 := range directions {
            nextCol1 := col1 + directions[dir1]
            nextCol2 := col2 + directions[dir2]

            if nextCol1 < 0 || nextCol1 >= cols || nextCol2 < 0 || nextCol2 >= cols {
                continue
            } 

            result := helper(grid, memo, rows, cols, row + 1, nextCol1, nextCol2)
            if col1 == col2 {
                maxi = max(maxi, grid[row][col1] + result)
            } else {
                maxi = max(maxi, grid[row][col1] + grid[row][col2] + result)
            }  
        }
    }

    memo[row][col1][col2] = maxi

    return memo[row][col1][col2]
}
