func checkString(s string) bool {
    for i := 1; i < len(s); i++ {
        if s[i-1] == 'b' && s[i] == 'a' {
            return false
        }
    }

    return true
}