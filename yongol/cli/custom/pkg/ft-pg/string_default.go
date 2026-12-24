//ff:func feature=ftpg type=util control=iteration dimension=1
//ff:what stringDefault — 열 DEFAULT 원문이 문자열 리터럴('x', 뒤에 ::형 변환 허용)이면 그 값
package ftpg

import "strings"

// stringDefault returns the value of a DEFAULT expression that is one
// string literal ('x', a doubled quote standing for one), optionally cast
// ('x'::text, 'x'::character varying). ok is false for anything else.
func stringDefault(def string) (string, bool) {
	s := strings.TrimSpace(def)
	if !strings.HasPrefix(s, "'") {
		return "", false
	}
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		if s[i] != '\'' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 < len(s) && s[i+1] == '\'' {
			b.WriteByte('\'')
			i++
			continue
		}
		rest := strings.TrimSpace(s[i+1:])
		return b.String(), rest == "" || (strings.HasPrefix(rest, "::") && !strings.Contains(rest, "'"))
	}
	return "", false
}
