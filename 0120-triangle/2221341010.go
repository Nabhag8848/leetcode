func minimumTotal(triangle [][]int) int {
    rows := len(triangle)

    memo := make([]int, 1)

    memo[0] = triangle[0][0]

    for row := range rows {
        temp := make([]int, row + 1)
        for col := range row + 1  {
            if row == 0 && col == 0 {
                temp[0] = triangle[row][col]
                continue
            }

            up := math.MaxInt
            diagonal := math.MaxInt
            
            if row > 0 {
                if col < row {
                    up = memo[col]
                }

                if col > 0 {
                    diagonal = memo[col - 1]
                }
            }

            temp[col] = triangle[row][col] + min(up, diagonal)
        }

        memo = temp
    }

    result := math.MaxInt

    for col := range memo {
        result = min(result, memo[col])
    }

    return result 
}
