//ff:func feature=style type=util control=iteration dimension=1
//ff:what significant — 공백·주석을 뺀 토큰만 남긴다
package style

// significant returns toks without whitespace and comments.
func significant(toks []tok) []tok {
	var out []tok
	for _, t := range toks {
		if !isSpace(t) {
			out = append(out, t)
		}
	}
	return out
}
