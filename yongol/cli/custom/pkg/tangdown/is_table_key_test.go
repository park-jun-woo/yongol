//ff:func feature=tangdown type=test control=sequence
//ff:what isTableKey — snake_case 테이블 키만 참인지 본다
package tangdown

import "testing"

func TestIsTableKey(t *testing.T) {
	if !isTableKey("user_roles2") {
		t.Error("user_roles2 should be a table key")
	}
	if isTableKey("Users") || isTableKey("2x") || isTableKey("") {
		t.Error("Users, 2x and empty should not be table keys")
	}
}
