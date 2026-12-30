/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func searchBST(root *TreeNode, val int) *TreeNode {
    curr := root

	for curr != nil {
		if curr.Val == val {
			return curr
		} else if curr.Val < val {
			curr = curr.Right
		} else {
			curr = curr.Left
		}
	}

	return curr
}
