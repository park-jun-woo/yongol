//ff:func feature=tgpg type=test control=sequence
//ff:what TGPGV-003 — 테이블 행 키 아래 없는 열만, 경로 위치로. 한 단계 경로·테이블 아닌 뿌리는 아님
package tgpg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTgpgv003UnknownRowColumn(t *testing.T) {
	at := diagnostic.Pos{File: "services/users.md", Line: 9}
	users := schema.Table{Name: "user_sessions", Columns: []schema.Column{{Name: "id"}, {Name: "revoked_at"}}}
	in := &input{Tables: map[string][]schema.Table{"user_sessions": {users}}, Refs: []tangdown.Reference{
		{Steps: []string{"user-sessions", "revoked"}, Pos: at},
		{Steps: []string{"user-sessions", "revoked-at"}},
		{Steps: []string{"user-sessions"}},
		{Steps: []string{"current-claim", "role"}},
	}}
	got := tgpgv003UnknownRowColumn(in)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != `context path 맥락["user-sessions"]["revoked"] reads column revoked of table user_sessions, which has no such column` {
		t.Fatalf("fire: %+v", got)
	}
	in.Refs = in.Refs[1:]
	if got := tgpgv003UnknownRowColumn(in); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
