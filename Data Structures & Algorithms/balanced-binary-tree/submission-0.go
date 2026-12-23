/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func GetHeight(root *TreeNode) int {
	if root == nil {
		return 0
	}

	left := GetHeight(root.Left)
	if left == -1 {
		return -1
	}
	
	right := GetHeight(root.Right)
	if right == -1 {
		return -1
	}

	if left-right > 1 || right-left > 1 {
		return -1
	}

	return 1 + max(left, right)
}

func isBalanced(root *TreeNode) bool {
	return GetHeight(root) != -1
}
