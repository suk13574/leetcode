func isPrefixString(s string, words []string) bool {
    n := len(s)
    pos := 0
    
    for _, word := range words {
        for i := 0; i < len(word); i++ {
            if pos >= n {
                return false
            }

            if s[pos] != word[i] {
                return false
            }
            pos++
        }

        if pos == n {
            return true
        }
    }

    return false
}