//ff:func feature=hurl type=util control=selection
//ff:what regexMessage — Go 정규식 오류를 Rust regex 문구로. Rust는 받는 구문(중첩 반복, 큰 반복 수, x·u·R 깃발 등)이면 ""
package hurl

import (
	"regexp/syntax"
	"strings"
)

// regexMessage gives the Rust regex wording of a Go regexp/syntax error, or
// "" when the Rust crate accepts what Go rejects: nested repetitions
// ("a**"), repeat counts over 1000, the flags x, u and R, set operations in
// classes ("[a--b]"), Unicode classes Go does not know, and Go's size
// limits. Other errors keep Go's text.
func regexMessage(se *syntax.Error) string {
	switch se.Code {
	case syntax.ErrMissingParen:
		return "unclosed group"
	case syntax.ErrUnexpectedParen:
		return "unopened group"
	case syntax.ErrMissingBracket:
		return "unclosed character class"
	case syntax.ErrMissingRepeatArgument:
		return "repetition operator missing expression"
	case syntax.ErrTrailingBackslash:
		return "incomplete escape sequence, reached end of pattern prematurely"
	case syntax.ErrInvalidNamedCapture:
		return "invalid capture group character"
	case syntax.ErrInvalidEscape:
		return escapeMessage(se.Expr)
	case syntax.ErrInvalidCharRange:
		return charRangeMessage(se.Expr)
	case syntax.ErrInvalidRepeatSize:
		return repeatSizeMessage(se.Expr)
	case syntax.ErrInvalidPerlOp:
		return perlOpMessage(se.Expr)
	case syntax.ErrInvalidRepeatOp, syntax.ErrLarge, syntax.ErrNestingDepth:
		return ""
	}
	return strings.TrimSpace(string(se.Code) + ": `" + se.Expr + "`")
}
