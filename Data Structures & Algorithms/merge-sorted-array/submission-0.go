func merge(nums1 []int, m int, nums2 []int, n int) {
	p1 := m - 1
	p2 := n - 1
	end := len(nums1)-1

	for p1 >= 0 && p2 >= 0 {
		if nums1[p1] >= nums2[p2] {
			nums1[end] = nums1[p1]
			p1--
			end--
		} else {
			nums1[end] = nums2[p2]
			p2--
			end--
		}
	}
	
	if p2 >= 0 {
		copy(nums1[0:end+1], nums2[0:p2+1])
	}
}
