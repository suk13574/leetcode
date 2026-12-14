func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])
    
    res := 0

	dp := make([][]int, m+2)
	for i := 0; i < m+2; i++ {
		dp[i] = make([]int, n+2)
	}

	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if grid[i][j] == 0 {
				continue
			}

			dp[i+1][j+1] = min(dp[i+2][j], dp[i+2][j+1], dp[i+2][j+2]) + 1
            
            if dp[i+1][j+1] >= 2 {
                res += dp[i+1][j+1] - 1
            }
		}
	}

    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if grid[i][j] == 0 {
                continue
            }

            dp[i+1][j+1] = min(dp[i][j], dp[i][j+1], dp[i][j+2]) + 1

            if dp[i+1][j+1] >= 2 {
                res += dp[i+1][j+1] - 1
            }
        }
    }

    return res
}