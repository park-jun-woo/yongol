//ff:func feature=hurl type=test-helper control=selection
//ff:what describeError — 파싱 오류를 "줄:열 recoverable|fatal 문구"로(오류가 없으면 "")
package hurl

import "fmt"

// describeError renders err as "line:col recoverable message" or
// "line:col fatal message", or "" for nil, so a test compares one string.
func describeError(err *parseError) string {
	switch {
	case err == nil:
		return ""
	case err.recoverable:
		return fmt.Sprintf("%d:%d recoverable %s", err.pos.Line, err.pos.Col, err.message())
	default:
		return fmt.Sprintf("%d:%d fatal %s", err.pos.Line, err.pos.Col, err.message())
	}
}
