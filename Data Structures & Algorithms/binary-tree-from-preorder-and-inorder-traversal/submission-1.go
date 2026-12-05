/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	// this is mapping the value to the index in the in order list.
    indexInOrder := map[int]int{}

	for i, v := range inorder {
		indexInOrder[v] = i
	}

	preOrderIndex := 0 // this will always be the "root" of the "current" problem.

	var subProblem func(l, r int) *TreeNode
	subProblem = func(l, r int) *TreeNode {
		if l > r {
			return nil
		}

		current := preorder[preOrderIndex]
		preOrderIndex++

		return &TreeNode{
			Val: current,
			Left: subProblem(l, indexInOrder[current] - 1),
			Right: subProblem(indexInOrder[current] + 1, r),
		}
	}

	return subProblem(0, len(preorder)-1)
}
