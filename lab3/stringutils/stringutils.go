// Package stringutils предоставляет утилиты для работы со строками.
package stringutils

// Reverse переворачивает строку (корректно работает с Unicode).
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Longest возвращает самую длинную строку из среза.
// Если срез пуст — возвращает пустую строку.
func Longest(lines []string) string {
	longest := ""
	for _, s := range lines {
		if len([]rune(s)) > len([]rune(longest)) {
			longest = s
		}
	}
	return longest
}