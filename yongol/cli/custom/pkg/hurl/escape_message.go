//ff:func feature=hurl type=util control=sequence
//ff:what escapeMessage — 잘못된 이스케이프: 숫자면 "backreferences are not supported", 아니면 "unrecognized escape sequence"
package hurl

// escapeMessage words an invalid escape as the Rust crate does: "\1" is a
// backreference, anything else an unrecognized escape.
func escapeMessage(expr string) string {
	if len(expr) > 1 && isDigit(rune(expr[1])) {
		return "backreferences are not supported"
	}
	return "unrecognized escape sequence"
}
