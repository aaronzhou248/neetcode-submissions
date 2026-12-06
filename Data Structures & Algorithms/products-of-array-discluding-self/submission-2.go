func productExceptSelf(nums []int) []int {
	// naive solution is to just calculate it for each number.
	// this is O(n^2) and is O(n) space.

	// to do better, we need O(n) space and O(n) operations.
	// generally, we know that we will need some constant # of copies.

	// for this case, we need to build the solution from left to right
	// and from right to left and then coalesce the solutions into the
	// final solution.

	n := len(nums)
	lp, rp := 1, 1
	lps, rps := make([]int, n), make([]int, n)

	for i := range n {
		lp *= nums[i]
		rp *= nums[n-i-1]
		lps[i] = lp
		rps[n-i-1] = rp
	}

	output := make([]int, n)
	for i := range n {
		current := 1
		if i > 0 {
			current *= lps[i-1]
		}
		if i < n - 1 {
			current *= rps[i+1]
		}
		output[i] = current
	}

	return output
}
