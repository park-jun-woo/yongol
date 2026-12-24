//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what paTexts — 토큰 목록의 글을 "|"로 이어 한 줄로 만든다
package style

import "strings"

// paTexts joins the texts of toks with "|".
func paTexts(toks []tok) string {
	var parts []string
	for _, t := range toks {
		parts = append(parts, t.text)
	}
	return strings.Join(parts, "|")
}
