/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

 func findMinValNode(node *TreeNode) *TreeNode {
	curr := node

	for curr != nil && curr.Left != nil {
		curr = curr.Left
	}

	return curr
 }
 
func deleteNode(root *TreeNode, key int) *TreeNode {
    if root == nil {
		return root
	}

	if key < root.Val {
		root.Left = deleteNode(root.Left, key)
	} else if key > root.Val {
		root.Right = deleteNode(root.Right, key)
	} else {
		if root.Right == nil {
			return root.Left
		} else if root.Left == nil {
			return root.Right
		} else {
			minNode := findMinValNode(root.Right)
			root.Val = minNode.Val
			root.Right = deleteNode(root.Right, minNode.Val)
		}
	}

	return root
}
