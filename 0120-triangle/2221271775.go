func minimumTotal(triangle [][]int) int {
    rows := len(triangle) - 1
    cols := len(triangle[rows]) - 1

    memo := make([][]int, rows + 1)

    for row := range memo {
        memo[row] = make([]int, row + 1)
    }

    memo[0][0] = triangle[0][0]

    for row := range rows + 1 {
        for col := range row + 1  {
            if row == 0 && col == 0 {
                continue
            }

            up := math.MaxInt
            diagonal := math.MaxInt
            
            if row > 0 {
                if col < row {
                    up = memo[row - 1][col]
                }

                if col > 0 {
                    diagonal = memo[row - 1][col - 1]
                }
            }

            memo[row][col] = triangle[row][col] + min(up, diagonal)
        }
    }

    result := math.MaxInt

    for col := range cols + 1 {
        result = min(result, memo[rows][col])
    }

    return result 
}
