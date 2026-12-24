//ff:func feature=generate type=util control=sequence
//ff:what sqlName — DDL이 접은 이름 하나를 따옴표 친 SQL 식별자로
package generate

import "strings"

func sqlName(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
