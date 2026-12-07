func solve(board [][]byte) {
	if len(board) == 0 {
		return
	}
	rows, cols := len(board), len(board[0])

	// Mark every 'O' reachable from the border as safe ('#').
	var mark func(r, c int)
	mark = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != 'O' {
			return
		}
		board[r][c] = '#' // doubles as "visited"
		mark(r-1, c)
		mark(r+1, c)
		mark(r, c-1)
		mark(r, c+1)
	}

	// 1. Start a flood from every border cell.
	for r := range rows {
		mark(r, 0)
		mark(r, cols-1)
	}
	for c := range cols {
		mark(0, c)
		mark(rows-1, c)
	}

	// 2. Whatever 'O' is left is enclosed → 'X'; safe '#' → back to 'O'.
	for r := range rows {
		for c := range cols {
			switch board[r][c] {
			case 'O':
				board[r][c] = 'X'
			case '#':
				board[r][c] = 'O'
			}
		}
	}
}