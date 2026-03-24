package main

import "regexp"

var hotItemRegex = regexp.MustCompile(`(#\d+#)Hot Promo\s*(\d+\s*Hari)[^#]*?DATA\s+National\s*(\d+\s*GB)[^#]*?(#\d+)`)

func parseHotResponse(response string) string {
	return hotItemRegex.ReplaceAllString(response, "${1}${2}, ${3}${4}")
}
