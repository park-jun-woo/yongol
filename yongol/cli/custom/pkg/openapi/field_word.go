//ff:func feature=openapi type=util control=sequence
//ff:what fieldWord — 필드 이름을 소문자로, _·- 를 빼서(newPassword, new_password → newpassword)
package openapi

import "strings"

// fieldWord folds a field name for suffix matching: lower case, without
// "_" and "-", so newPassword, new_password and new-password agree.
func fieldWord(name string) string {
	return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(name))
}
