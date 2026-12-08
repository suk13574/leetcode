func minimumAverageDifference(nums []int) int {
	n := len(nums)

	prefix := make([]int64, n+1)

	for i, num := range nums {
		prefix[i+1] = prefix[i] + int64(num)
	}

	minDiff := int64(math.MaxInt64)
	res := 0
	for i := 0; i < n; i++ {
		l := i + 1
		r := n - l

		avgL := prefix[l] / int64(l)

		avgR := int64(0)
		if r != 0 {
			avgR = (prefix[n] - prefix[l]) / int64(r)
		}

		diff := abs(avgL - avgR)

		if diff < minDiff {
			minDiff = diff
			res = i
		}
	}

	return res
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}