
// Join returns one string that Split turns back into words.
func Join(words []string) string {
	quoted := make([]string, len(words))
	for i, word := range words {
		plain := word != ""
		for _, r := range word {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./:=@%+,", r) {
				plain = false
			}
		}
		if !plain {
			word = "'" + strings.Replace(word, "'", `'\''`, -1) + "'"
		}
		quoted[i] = word
	}
	return strings.Join(quoted, " ")
}
