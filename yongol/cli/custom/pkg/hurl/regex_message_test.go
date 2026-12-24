//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what regexMessage — Go 정규식 오류 코드마다 Rust 문구, Rust가 받는 것은 "", 모르는 코드는 Go 문구
package hurl

import (
	"regexp/syntax"
	"testing"
)

func TestRegexMessage(t *testing.T) {
	cases := []struct {
		code syntax.ErrorCode
		expr string
		want string
	}{
		{syntax.ErrMissingParen, "(a", "unclosed group"},
		{syntax.ErrUnexpectedParen, ")", "unopened group"},
		{syntax.ErrMissingBracket, "[a", "unclosed character class"},
		{syntax.ErrMissingRepeatArgument, "*", "repetition operator missing expression"},
		{syntax.ErrTrailingBackslash, "", "incomplete escape sequence, reached end of pattern prematurely"},
		{syntax.ErrInvalidNamedCapture, "(?P<1>", "invalid capture group character"},
		{syntax.ErrInvalidEscape, `\Z`, "unrecognized escape sequence"},
		{syntax.ErrInvalidCharRange, "z-a", "invalid character class range, the start must be <= the end"},
		{syntax.ErrInvalidRepeatSize, "{1001}", ""},
		{syntax.ErrInvalidPerlOp, "(?x", ""},
		{syntax.ErrInvalidRepeatOp, "**", ""},
		{syntax.ErrLarge, "", ""},
		{syntax.ErrNestingDepth, "", ""},
		{syntax.ErrInvalidUTF8, "\xff", "invalid UTF-8: `\xff`"},
	}
	for _, c := range cases {
		if got := regexMessage(&syntax.Error{Code: c.code, Expr: c.expr}); got != c.want {
			t.Errorf("regexMessage(%s, %q) = %q, want %q", c.code, c.expr, got, c.want)
		}
	}
}
