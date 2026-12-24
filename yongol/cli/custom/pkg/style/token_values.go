//ff:func feature=style type=util control=iteration dimension=1
//ff:what tokenValues — 네임스페이스 하나의 키 → 값(값 토큰만)
package style

// tokenValues maps every key of namespace ns to its value.
func tokenValues(tokens []Token, ns string) map[string]string {
	out := map[string]string{}
	for _, t := range scaleTokens(tokens, ns) {
		out[t.Key] = t.Value
	}
	return out
}
