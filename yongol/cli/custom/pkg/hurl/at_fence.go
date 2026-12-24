//ff:func feature=hurl type=parser control=sequence
//ff:what atFence — 커서가 "```" 앞이거나 글 끝인지(여러 줄 글의 끝)
package hurl

// atFence reports whether the cursor is at "```" or at the end of the text.
func atFence(r *reader) bool {
	return r.isEOF() || r.peekN(3) == "```"
}
