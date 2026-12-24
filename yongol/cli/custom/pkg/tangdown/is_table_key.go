//ff:func feature=tangdown type=util control=sequence
//ff:what isTableKey — 테이블 키 꼴(snake_case, ^[a-z][a-z0-9_]*$)인가
package tangdown

import "regexp"

var tableKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// isTableKey reports whether s has the form of a table key (a features
// tables key and DDL table name): lower snake_case.
func isTableKey(s string) bool {
	return tableKeyRe.MatchString(s)
}
