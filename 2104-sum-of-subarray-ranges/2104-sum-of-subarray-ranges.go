func subArrayRanges(nums []int) int64 {
	n := len(nums)

	sumExtreme := func(isMax bool) int64 {
		res := int64(0)
		stack := []int{}

		for i := 0; i <= n; i++ {
			for len(stack) > 0 {
				mid := stack[len(stack)-1]

				shouldPop := i == n

				if i < n {
					if isMax {
						shouldPop = nums[mid] < nums[i]
					} else {
						shouldPop = nums[mid] > nums[i]
					}
				}

				if !shouldPop {
					break
				}

				stack = stack[:len(stack)-1]

				L := -1
				if len(stack) > 0 {
					L = stack[len(stack)-1]
				}

				R := i

				res += int64(nums[mid]) *
					int64(mid-L) *
					int64(R-mid)
			}

			if i < n {
				stack = append(stack, i)
			}
		}

		return res
	}

	return sumExtreme(true) - sumExtreme(false)
}