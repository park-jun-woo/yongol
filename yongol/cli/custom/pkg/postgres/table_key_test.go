//ff:func feature=postgres type=test control=sequence
//ff:what tableKey — schema와 이름을 점으로 이어 테이블 키를 만든다
package postgres

import "testing"

func TestTableKey(t *testing.T) {
	if got := tableKey("public", "users"); got != "public.users" {
		t.Errorf("tableKey(public, users) = %q", got)
	}
	if got := tableKey("", "t"); got != ".t" {
		t.Errorf("tableKey(\"\", t) = %q", got)
	}
}
