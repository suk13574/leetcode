func longestArithmetic(nums []int) int {
    n := len(nums)

    left := make([]int, n)
    left[0], left[1] = 1, 2

    for i := 2; i < n; i++ {
        left[i] = 2

        gap1 := nums[i-1] - nums[i-2]
        gap2 := nums[i] - nums[i-1]

        if gap1 == gap2 {
            left[i] = left[i-1]+1
        }
    }

    right := make([]int, n)
    right[n-1], right[n-2] = 1, 2

    for i := n-3; i >= 0; i-- {
        right[i] = 2

        gap1 := nums[i+2] - nums[i+1]
        gap2 := nums[i+1] - nums[i]

        if gap1 == gap2 {
            right[i] = right[i+1]+1
        }
    }

    res := 0
    for i := 0; i < n; i++ {
        res = max(res, left[i])

        if i > 0 {
            res = max(res, left[i-1]+1)
        }

        if i < n-1 {
            res = max(res, right[i+1]+1)
        }

        if i > 0 && i < n-1 {
            diff := nums[i+1] - nums[i-1]

            if diff % 2 != 0 {
                continue
            }

            gap := diff/2
            
            l, r := 1, 1

            if i >= 2 && nums[i-1] - nums[i-2] == gap {
                l = left[i-1]
            }

            if i < n-2 && nums[i+2] - nums[i+1] == gap {
                r = right[i+1]
            }

            res = max(res, l+1+r)
        }
    }

    return res
}