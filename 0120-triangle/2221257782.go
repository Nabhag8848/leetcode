func minimumTotal(triangle [][]int) int {
    rows := len(triangle) - 1
    cols := len(triangle[rows]) - 1

    memo := make([][]int, rows)
    visited := make([][]bool, rows)

    for row := range memo {
        col := row + 1
        memo[row] = make([]int, col)
        visited[row] = make([]bool, col)
    }

    return helper(triangle, memo, visited, rows, cols, 0, 0)
}

func helper(traingle, memo [][]int, visited [][]bool, rows, cols, row, col int) int {
    if row == rows {
        return traingle[row][col]
    }

    if visited[row][col] {
        return memo[row][col]
    }

    down := math.MaxInt
    diagonal := math.MaxInt

    down = helper(traingle, memo, visited, rows, cols, row + 1, col)

    if col < cols {
        diagonal = helper(traingle, memo, visited, rows, cols, row + 1, col + 1)
    }

    memo[row][col] = traingle[row][col] + min(down, diagonal)
    visited[row][col] = true

    return memo[row][col]
}
