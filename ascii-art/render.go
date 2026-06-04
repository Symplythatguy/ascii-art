package main

import(
	"strings"
)

func RenderLine(text string, banner map[rune][]string) []string {
	rows := make([]string, 8)
	for row := 0; row < 8; row++ {
		var sb strings.Builder
		for _, char := range text {
			sb.WriteString(banner[char][row])
		}
		rows[row] = sb.String()
	}
	return rows
}