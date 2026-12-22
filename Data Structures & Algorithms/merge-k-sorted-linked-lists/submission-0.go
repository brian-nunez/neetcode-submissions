/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

 func mergeLinkedLists(left *ListNode, right *ListNode) *ListNode {
	dummy := &ListNode{}
	curr := dummy

	for left != nil && right != nil {
		if left.Val <= right.Val {
			curr.Next = left
			left = left.Next
		} else {
			curr.Next = right
			right = right.Next
		}
		curr = curr.Next
	}

	if left != nil {
		curr.Next = left
	}
	if right != nil {
		curr.Next = right
	}

	return dummy.Next
 }

 func divide(
	lists []*ListNode,
	startIndex int,
	endIndex int,
 ) *ListNode {
	if endIndex == startIndex {
		return lists[startIndex]
	}
	
	middleIndex := (endIndex + startIndex) / 2

	left  := divide(lists, startIndex, middleIndex)
	right := divide(lists, middleIndex+1, endIndex)

	return mergeLinkedLists(left, right)
 }

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}

	return divide(lists, 0, len(lists) - 1)
}
