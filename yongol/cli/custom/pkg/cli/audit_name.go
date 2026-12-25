//ff:func feature=cli type=util control=sequence
//ff:what auditName — 감사 자료에 실을 이름이 비었거나 제어 문자·따옴표·경로 구분자 같은 위험 문자를 담으면 거부한다
package cli

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// auditName refuses a name that is empty, is not UTF-8, or holds a
// character that does not print (control, bidirectional, line separator)
// or that quotes, escapes or separates paths. kind names it in the error.
func auditName(kind, name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s is empty", kind)
	}
	if !utf8.ValidString(name) || strings.ContainsAny(name, "\"'`\\/<>&;") ||
		strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return fmt.Errorf("%s %q has an unsafe character", kind, name)
	}
	return nil
}
