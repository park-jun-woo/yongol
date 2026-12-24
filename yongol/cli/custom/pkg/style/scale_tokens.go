//ff:func feature=style type=util control=iteration dimension=1
//ff:what scaleTokens — 테마에서 네임스페이스 하나의 값 토큰(키 있음, 초기화·하위 속성 아님)
package style

// scaleTokens returns the tokens of namespace ns that carry a value of
// the scale: a key, no reset, no sub-property.
func scaleTokens(tokens []Token, ns string) []Token {
	var out []Token
	for _, t := range tokens {
		if t.Namespace == ns && t.Key != "" && !t.Reset && t.Sub == "" {
			out = append(out, t)
		}
	}
	return out
}
