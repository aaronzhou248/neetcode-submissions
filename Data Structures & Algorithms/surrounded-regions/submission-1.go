func solve(board [][]byte) {
	// y is the # of rows
	// x is the # of columns
	y := len(board)
	x := len(board[0])
    visited := make([][]bool, y)
	for row := range y {
		visited[row] = make([]bool, x)
	}
	var currentIsland [][]int // list of row/col of the current island.

	var flood func(row, col int) bool // return true if it's safe.
	flood = func(row, col int) bool {
		if row < 0 || row >= y || col < 0 || col >= x {
			return false
		}
		if visited[row][col] {
			return false
		}
		visited[row][col] = true
		edge := false
		if board[row][col] == 'O' {
			currentIsland = append(currentIsland, []int{row, col})
			if row == 0 || row == y - 1 || col == 0 || col == x - 1 {
				edge = true
			}
			edge = flood(row - 1, col) || edge
			edge = flood(row + 1, col) || edge
			edge = flood(row, col - 1) || edge
			edge = flood(row, col + 1) || edge
		}
		return edge
	}

	for row := range y {
		for col := range x {
			if board[row][col] == 'O' {
				currentIsland = [][]int{}
				edge := flood(row, col)
				if !edge {
					for _, land := range currentIsland {
						board[land[0]][land[1]] = 'X'
					}
				}
			} else {
				visited[row][col] = true
			}
		}
	}
}
