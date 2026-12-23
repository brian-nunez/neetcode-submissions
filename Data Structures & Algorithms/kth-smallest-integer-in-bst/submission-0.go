/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
	count := 0
	value := 0
	var dfs func (*TreeNode) bool
	dfs = func (root *TreeNode) bool {
		if root == nil {
			return false
		}

		if dfs(root.Left) {
			return true
		}
		count++
		if count == k {
			value = root.Val
			return true
		}
		if dfs(root.Right) {
			return true
		}

		return false
	}

	dfs(root)

	return value
}
