//ff:func feature=tangdown type=util control=sequence
//ff:what rowKey — 자원(테이블 키)의 행을 담는 맥락 키(snake_case를 kebab-case로)
package tangdown

import "strings"

// rowKey is the context key a resource document reads its table's row
// from: the table key with underscores turned into hyphens
// (workflows → workflows, execution_logs → execution-logs).
func rowKey(table string) string {
	return strings.ReplaceAll(table, "_", "-")
}
