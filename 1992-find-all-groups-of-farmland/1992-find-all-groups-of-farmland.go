func findFarmland(land [][]int) [][]int {
	m, n := len(land), len(land[0])

	findGroup := func(r, c int) []int {
        maxR := r
        for maxR < m && land[maxR][c] == 1 {
            maxR++
        }

        maxC := c
        for maxC < n && land[r][maxC] == 1 {
            maxC++
        }

        return []int{r, c, maxR - 1, maxC - 1}
	}

	res := [][]int{}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
            if land[i][j] == 0 {
                continue
            }

            if i > 0 && land[i-1][j] == 1 {
                continue
            }
            
            if j > 0 && land[i][j-1] == 1 {
                continue
            }

            res = append(res, findGroup(i, j))
		}
	}

	return res
}