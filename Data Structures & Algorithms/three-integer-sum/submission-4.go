import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	n := len(nums)
	output := [][]int{}

	for i := range n {
		if i > 0 && nums[i] == nums[i-1] {
			continue // we should skip numbers which have already been checked.
		}
		l, r := i + 1, n - 1
		for l < r {
			current := nums[i] + nums[l] + nums[r]
			if current == 0 {
				output = append(output, []int{nums[i], nums[l], nums[r] })
				l++
				r--
				for l < n - 1 && nums[l] == nums[l-1] {
					l += 1
				}
				for r > 0 && nums[r] == nums[r+1] {
					r -= 1
				}
			} else if current < 0 {
				l++
			} else {
				r--
			}
		}
	}
	return output
}
