package utils

func TruncateString(value string, maxCharacters int) string {
	characters := []rune(value)
	return string(characters[:min(len(characters), maxCharacters)])
}
