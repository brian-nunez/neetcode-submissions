/**
 * Forward declaration of isBadVersion API.
 * @param   version   your guess about first bad version
 * @return            true if current version is bad
 *                    false if current version is good
 * func isBadVersion(version int) bool;
 */

func firstBadVersion(n int) int {
    left := 1
	right := n

	for left <= right {
		mid := left + (right - left) / 2

		ans := isBadVersion(mid)
		leftAns := isBadVersion(mid-1)

		if ans && !leftAns {
			return mid
		} else if ans {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return -1
}
