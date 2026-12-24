//ff:func feature=style type=parser control=iteration dimension=1
//ff:what splitUtilities — @apply 머리 토큰을 공백·주석으로 나눠 유틸리티 목록으로
package style

// splitUtilities splits the tokens after @apply at whitespace and comments,
// as Tailwind splits @apply, so "px-0.5" (an ident and a number token)
// stays one utility.
func splitUtilities(s *Sheet, toks []tok) []Utility {
	var out []Utility
	text, start := "", 0
	for _, t := range append(toks, tok{tt: spaceTok}) {
		if !isSpace(t) {
			start = pick(text == "", t.off, start)
			text += t.text
			continue
		}
		if text != "" {
			out = append(out, newUtility(s, text, start))
			text = ""
		}
	}
	return out
}
