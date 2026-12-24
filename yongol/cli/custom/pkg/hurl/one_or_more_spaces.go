//ff:func feature=hurl type=parser control=sequence
//ff:what oneOrMoreSpaces — 공백·탭을 하나 이상 읽는다. 없으면 회복 불가 "expecting a space"
package hurl

// oneOrMoreSpaces reads one or more spaces and tabs. Without one it fails
// non-recoverably at the cursor (one_or_more turns the first failure
// non-recoverable).
func oneOrMoreSpaces(r *reader) (string, *parseError) {
	if c, ok := r.peek(); !ok || !isSpace(c) {
		return "", &parseError{pos: r.here(), kind: errSpace}
	}
	return zeroOrMoreSpaces(r), nil
}
