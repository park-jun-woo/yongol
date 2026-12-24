//ff:func feature=style type=util control=iteration dimension=1
//ff:what indexOf — 토큰 열에서 같은 오프셋 토큰의 자리
package style

// indexOf returns the index of the token at t's offset in toks, or -1.
func indexOf(toks []tok, t tok) int {
	for i, x := range toks {
		if x.off == t.off {
			return i
		}
	}
	return -1
}
