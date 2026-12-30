/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
    list := [][]int{}

	if root == nil {
		return list
	}

	queue := []*TreeNode{}
	queue = append(queue, root)

	i := 0
	for len(queue) > 0 {
		list = append(
			list,
			make([]int, len(queue)),
		)

		for j := 0; j < len(list[i]); j++ {
			node := queue[0]
			queue = queue[1:]

			list[i][j] = node.Val

			if node.Left != nil {
				queue = append(queue, node.Left)
			}

			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		i++
	}

	return list
}
