//ff:func feature=style type=util control=iteration dimension=1
//ff:what mergeTokens — 같은 이름 토큰을 하나로 합친다(첫 자리에 마지막 선언 값)
package style

// mergeTokens returns tokens with one token per name: a later declaration
// of a name replaces the earlier one in its place. The last declaration of
// a name wins, as in CSS. tokens is not changed.
func mergeTokens(tokens []Token) []Token {
	var out []Token
	idx := map[string]int{}
	for _, t := range tokens {
		if i, ok := idx[t.Name]; ok {
			out[i] = t
			continue
		}
		idx[t.Name] = len(out)
		out = append(out, t)
	}
	return out
}
