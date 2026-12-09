func matchReplacement(s string, sub string, mappings [][]byte) bool {
    n := len(sub)

    var mapping [1 << 8][1 << 8]bool

    for _, m := range mappings {
       mapping[m[0]][m[1]] = true
    }

    for l := 0; l+n-1 < len(s); l++ {
        pos := 0

        for ; pos < n; pos++ {
            ch1 := s[l+pos]
            ch2 := sub[pos]
            
            if ch1 != ch2 && !mapping[ch2][ch1] {
                break
            }
        }

        if pos == n {
            return true
        }
    }

    return false
}