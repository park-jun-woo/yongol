//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.spanText — 토큰 from부터 last까지의 원문
package postgres

// spanText returns the source text from the start of token from to the
// end of token last, or "" when the span is empty.
func (f *sourceFile) spanText(from, last int) string {
	if last < from || from >= len(f.tokens) {
		return ""
	}
	return f.text[f.tokens[from].Start:f.tokens[last].End]
}
