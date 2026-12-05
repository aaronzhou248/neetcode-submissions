func findRedundantConnection(edges [][]int) []int {
    adj := map[int][]int{} // we just need to know the # of connections that the edge has

	for _, edge := range edges {
		node1, node2 := edge[0], edge[1]

		if _, succ := adj[node1]; !succ {
			adj[node1] = []int{node2}
		} else {
			adj[node1] = append(adj[node1], node2)
		}

		if _, succ := adj[node2]; !succ {
			adj[node2] = []int{node1}
		} else {
			adj[node2] = append(adj[node2], node1)
		}
	}

	// now we run DFS to find our node. We know that our edges are positive numbers, so we can use 0 to hold that we haven't started our cycle/that we've finished walking it back.
	cycleNumber := 0
	visited := make([]bool, len(edges)+1)
	cycleNumbers := map[int]struct{}{}

	var dfs func(i, parent int) bool
	dfs = func(i, parent int) bool {
		if visited[i] {
			cycleNumber = i
			return true
		}
		visited[i] = true
		for _, nb := range adj[i] {
			if nb == parent {
				continue
			}
			if dfs(nb, i) {
				if cycleNumber != 0 {
					cycleNumbers[i] = struct{}{}
					if i == cycleNumber {
						cycleNumber = 0 // walked back to the start of the cycle
					}
				}
				return true
			}
		}
		return false
	}
	dfs(1, 0)

	for k := len(edges) - 1; k >= 0; k-- {
		n1, n2 := edges[k][0], edges[k][1]
		_, ok1 := cycleNumbers[n1]
		_, ok2 := cycleNumbers[n2]
		if ok1 && ok2 {
			return edges[k]
		}
	}

	return nil
}
