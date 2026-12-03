type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)

	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}

	return &UnionFind{
		parent: parent,
		size:   size,
	}
}

func (uf *UnionFind) Find(a int) int {
	if uf.parent[a] != a {
		uf.parent[a] = uf.Find(uf.parent[a])
	}

	return uf.parent[a]
}

func (uf *UnionFind) Union(a, b int) {
	a, b = uf.Find(a), uf.Find(b)

	if a == b {
		return
	}

	if uf.size[a] < uf.size[b] {
		a, b = b, a
	}

	uf.parent[b] = a
	uf.size[a] += uf.size[b]
}

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)

	uf := NewUnionFind(n)

	for _, p := range pairs {
		uf.Union(p[0], p[1])
	}

	groups := make(map[int][]int)
	for i := 0; i < n; i++ {
		root := uf.Find(i)
		groups[root] = append(groups[root], i)
	}

	res := make([]byte, n)

	for _, g := range groups {
		chars := make([]byte, len(g))
		for i, idx := range g {
			chars[i] = s[idx]
		}

		sort.Slice(chars, func(i, j int) bool {
			return chars[i] < chars[j]
		})

		for i, idx := range g {
			res[idx] = chars[i]
		}
	}

	return string(res)
}