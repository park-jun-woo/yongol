//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestAuditName — 평범한 이름과 타입은 받고 빈 이름과 위험 문자는 거부한다
package cli

import "testing"

func TestAuditName(t *testing.T) {
	for name, ok := range map[string]bool{
		"users": true, "사용자": true, "1.1.0+build-2": true, "numeric(10,2)[]": true, "a$b c": true,
		"": false, " ": false, "a\nb": false, "a\x00": false, "a\u202eb": false, "a\u2028b": false,
		`a"b`: false, "a'b": false, "a`b": false, `a\b`: false, "../a": false, "<a>": false, "a;b": false, "\xff": false,
	} {
		if err := auditName("table", name); (err == nil) != ok {
			t.Errorf("%q: %v", name, err)
		}
	}
}
