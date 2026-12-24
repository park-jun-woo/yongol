//ff:func feature=generate type=util control=sequence
//ff:what sqlTable — manifest의 테이블 이름(table 또는 schema.table)을 따옴표 친 SQL 이름으로
package generate

import "strings"

func sqlTable(name string) string {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return sqlName(name)
	}
	return sqlName(name[:i]) + "." + sqlName(name[i+1:])
}
