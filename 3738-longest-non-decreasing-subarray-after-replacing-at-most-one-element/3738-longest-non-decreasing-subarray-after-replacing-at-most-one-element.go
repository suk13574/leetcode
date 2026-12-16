func longestSubarray(nums []int) int {
    n := len(nums)

    left := make([]int, n)
    right := make([]int, n)

    left[0] = 1
    right[n-1] = 1

    for i := 1; i < n; i++ {
        left[i] = 1

        if nums[i-1] <= nums[i] {
            left[i] = left[i-1] + 1
        }
    }

    for i := n-2; i >= 0; i-- {
        right[i] = 1

        if nums[i] <= nums[i+1] {
            right[i] = right[i+1] + 1
        }
    }

    res := 1

    for i := 0; i < n; i++ {
        res = max(res, left[i])

        if i > 0 {
            res = max(res, left[i-1]+1)
        }

        if i < n-1 {
            res = max(res, right[i+1]+1)
        }

        if i > 0 && i < n-1 && nums[i-1] <= nums[i+1] {
            res = max(res, left[i-1]+1+right[i+1])
        }
    }

    return res
}