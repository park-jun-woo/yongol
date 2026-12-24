//ff:func feature=postgres type=util control=iteration dimension=2
//ff:what sensitiveWord — 열 이름의 "_" 낱말 가운데 민감한 낱말(password, token, ssn …)이 있으면 그 낱말, 없으면 ""
package postgres

import (
	"slices"
	"strings"
)

// sensitiveWord returns the first sensitive word that appears in name as
// whole "_"-separated words, case ignored, a plural "s" allowed (pin
// matches pin_code and user_pins, not shipping), or "".
func sensitiveWord(name string) string {
	words := strings.Split(strings.ToLower(name), "_")
	for _, w := range sensitiveWords {
		parts := strings.Split(w, "_")
		for i := 0; i+len(parts) <= len(words); i++ {
			if slices.EqualFunc(words[i:i+len(parts)], parts, func(word, part string) bool { return word == part || word == part+"s" }) {
				return w
			}
		}
	}
	return ""
}
