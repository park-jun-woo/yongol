//ff:func feature=hurl type=parser control=sequence
//ff:what zeroOrMoreSpaces — 공백·탭을 모두 읽는다(실패하지 않음)
package hurl

// zeroOrMoreSpaces reads every space and tab at the cursor.
func zeroOrMoreSpaces(r *reader) string {
	return r.readWhile(isSpace)
}
