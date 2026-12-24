//ff:func feature=hurl type=util control=sequence
//ff:what checkRegex — 정규식을 Rust regex처럼 검사(Go RE2로 문법 확인, Rust만 받는 것은 받음). 오류 문구와 Go 오류 원문, 또는 ""
package hurl

import (
	"errors"
	"regexp"
	"regexp/syntax"
	"strings"
)

// checkRegex returns why Hurl 6.0.0 would reject pattern, or "". Hurl
// compiles patterns with the Rust regex crate. Its syntax is close to Go's
// RE2 but not the same: a "{" that starts no counted repetition is an error
// in Rust and a literal in Go, so that is checked first (badBrace); then
// Go's parser runs and regexMessage turns its error into Rust's wording,
// or into "" for patterns only Go rejects. A pattern is never rejected
// unless both would reject it. The second result is Go's error text the
// message was reworded from ("" for badBrace, which Go does not reject),
// so the diagnostic keeps it as Basis.
func checkRegex(pattern string) (string, string) {
	if i := badBrace(pattern); i >= 0 {
		if strings.Contains(pattern[i:], "}") {
			return "repetition quantifier expects a valid decimal", ""
		}
		return "unclosed counted repetition", ""
	}
	_, err := regexp.Compile(pattern)
	var se *syntax.Error
	if !errors.As(err, &se) {
		return "", ""
	}
	msg := regexMessage(se)
	if msg == "" {
		return "", ""
	}
	return msg, se.Error()
}
