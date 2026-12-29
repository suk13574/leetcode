import "math/bits"

func maxProfit(n int, edges [][]int, score []int) int {
	prereq := make([]int, n)

	for _, e := range edges {
		u, v := e[0], e[1]
		mask := 1 << u
		prereq[v] |= mask
	}

	dp := make([]int, 1<<n)
	for i := 0; i < len(dp); i++ {
		dp[i] = -1
	}
	dp[0] = 0

	for mask := 0; mask < (1 << n); mask++ {
		if dp[mask] == -1 {
			continue
		}

		cnt := bits.OnesCount(uint(mask)) + 1

		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				continue
			}

			if prereq[i]&mask != prereq[i] {
				continue
			}

			nextMask := mask | (1 << i)
			dp[nextMask] = max(dp[nextMask], dp[mask]+cnt*score[i])
		}
	}

	return dp[(1<<n)-1]
}