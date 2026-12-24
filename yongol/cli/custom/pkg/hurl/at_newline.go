//ff:func feature=hurl type=parser control=sequence
//ff:what atNewline — 커서가 "\n" 또는 "\r\n" 앞인지
package hurl

// atNewline reports whether a newline ("\n" or "\r\n") starts at the cursor.
func atNewline(r *reader) bool {
	next := r.peekN(2)
	return next == "\r\n" || (next != "" && next[0] == '\n')
}
