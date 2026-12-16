    func longestSubarray(nums []int) int {
        n := len(nums)
        dp := make([][2]int, n+1)

        dp[0][0] = 1
        dp[0][1] = 1

        res := 1

        for i := 1; i < len(nums); i++ {
            dp[i][0] = 1
            dp[i][1] = 2

            if nums[i-1] <= nums[i] {
                dp[i][0] = dp[i-1][0]+1
                dp[i][1] = dp[i-1][1]+1
            }

            if i >= 2 && nums[i-2] <= nums[i] {
                dp[i][1] = max(dp[i][1], dp[i-2][0]+2)
            }

            res = max(res, dp[i][0], dp[i][1], dp[i-1][0]+1)
        }

        return res
    }