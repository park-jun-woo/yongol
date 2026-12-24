//ff:func feature=tgmo type=test control=sequence
//ff:what targetsColumn — SET 목록의 열 이름을 kebab으로 견줌(필드 대입도 그 열), 빈 목록은 거짓
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestTargetsColumn(t *testing.T) {
	tree, err := pg.Parse("UPDATE posts SET current_state = 'a', meta.f = 1")
	if err != nil {
		t.Fatal(err)
	}
	list := tree.GetStmts()[0].GetStmt().GetUpdateStmt().GetTargetList()
	if !targetsColumn(list, "current-state") || !targetsColumn(list, "meta") || targetsColumn(list, "status") || targetsColumn(nil, "status") {
		t.Fatal("targetsColumn")
	}
}
