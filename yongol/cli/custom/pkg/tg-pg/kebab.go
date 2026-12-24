//ff:func feature=tgpg type=util control=sequence
//ff:what kebab — DDL 이름(소문자 snake)을 맥락 키 꼴(kebab)로
package tgpg

import "strings"

// kebab returns the context key of a DDL table or column name: PostgreSQL
// folds unquoted names to lower case, and the generated model do writes
// each column under its kebab-case name (user_id → user-id).
func kebab(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), "_", "-")
}
