func minFallingPathSum(matrix [][]int) int {
    m := len(matrix)
    n := len(matrix[0])

    result := math.MaxInt32
    memo := make([][]int, m)
    visited := make([][]bool, m)

    for row := range m {
        memo[row] = make([]int, n)
        visited[row] = make([]bool, n)
    }
 
    for col := range n {
        result = min(result, helper(matrix, memo, m, n, 0, col, visited))
    }

    return result
}

func helper(matrix, memo [][]int, m, n, row, col int, visited[][]bool) int {
    if row == m - 1 {
        return matrix[row][col]
    }

    if visited[row][col] {
        return memo[row][col]
    }

    left := math.MaxInt32
    right := math.MaxInt32
    down := math.MaxInt32

    if row < m - 1 && col > 0 {
        left = helper(matrix, memo, m, n, row + 1, col - 1, visited)
    }

    if row < m - 1 {
        right = helper(matrix, memo, m, n, row + 1, col, visited)
    }

    if row < m - 1 && col < n - 1 {
        down = helper(matrix, memo, m, n, row + 1, col + 1, visited)
    }

    memo[row][col] = matrix[row][col] + min(down, min(left, right))
    visited[row][col] = true

    return memo[row][col]
}
