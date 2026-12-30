/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(inorder) <= 0  {
		return nil
	}

	root := &TreeNode{}
	root.Val = preorder[0]

	mid := 0

	// O(n) Time
	for i, n := range inorder {
		if n == preorder[0] {
			mid = i
		}
	}

	// Recursive O(n) Time and Space
	root.Left = buildTree(preorder[1:mid+1], inorder[:mid])
	root.Right = buildTree(preorder[mid+1:], inorder[mid+1:])

	return root
}
