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

	queue := []*TreeNode{root}
	
	for len(queue) > 0 {
		level := []int{}

		for _, node := range queue {
			curr := queue[0]
			queue = queue[1:]

			level = append(level, curr.Val)

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
	
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		
		list = append(list, level)
	}

	return list
}








