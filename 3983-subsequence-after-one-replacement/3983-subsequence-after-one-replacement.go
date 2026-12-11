func canMakeSubsequence(s string, t string) bool {
    n, m := len(s), len(t)

    if n > m {
        return false
    }

    si0, si1 := 0, 0

    for ti := 0 ; ti < m; ti++ {
        if s[si1] == t[ti] {
            si1++
        }

        si1 = max(si1, si0+1)

        if s[si0] == t[ti] {
            si0++
        }

        if si0 == n || si1 == n {
            return true
        }
    }

    return false
}