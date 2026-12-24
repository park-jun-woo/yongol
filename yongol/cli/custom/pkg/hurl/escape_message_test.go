//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what escapeMessage — "\숫자"는 역참조 미지원, 그 밖은 알 수 없는 이스케이프
package hurl

import "testing"

func TestEscapeMessage(t *testing.T) {
	cases := []struct{ expr, want string }{
		{`\1`, "backreferences are not supported"},
		{`\8`, "backreferences are not supported"},
		{`\Z`, "unrecognized escape sequence"},
		{`\`, "unrecognized escape sequence"},
	}
	for _, c := range cases {
		if got := escapeMessage(c.expr); got != c.want {
			t.Errorf("escapeMessage(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
