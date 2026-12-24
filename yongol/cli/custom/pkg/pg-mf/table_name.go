//ff:func feature=pgmf type=util control=sequence
//ff:what tableName — user_table 값에서 테이블 이름 부분(schema.table → table)
package pgmf

import "strings"

// tableName returns the table part of a user_table value: the text after
// the last '.', or the whole value when it is not schema-qualified.
func tableName(name string) string {
	return name[strings.LastIndex(name, ".")+1:]
}
