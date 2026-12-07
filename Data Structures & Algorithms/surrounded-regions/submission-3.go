func solve(board [][]byte) {
	if len(board) == 0 {
		return
	}
	rows, cols := len(board), len(board[0])
	queue := [][2]int{}

	// Bounds-check, only accept 'O', and mark it safe when it's queued.
	push := func(r, c int) {
		if r >= 0 && r < rows && c >= 0 && c < cols && board[r][c] == 'O' {
			board[r][c] = '#'
			queue = append(queue, [2]int{r, c})
		}
	}

	// 1. Seed with border 'O's only.
	for r := range rows {
		push(r, 0)
		push(r, cols-1)
	}
	for c := range cols {
		push(0, c)
		push(rows-1, c)
	}

	// 2. BFS: everything reachable from the border is safe.
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			push(p[0]+d[0], p[1]+d[1])
		}
	}

	// 3. Remaining 'O' is enclosed → 'X'; safe '#' → back to 'O'.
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