//ff:func feature=postgres type=test control=sequence
//ff:what checkSensitiveNames — 민감해 보이는 이름에 @sensitive·@nosensitive가 없는 열만 PGL-001(lint)로 진단하는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckSensitiveNames(t *testing.T) {
	p := func(line int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: line, Col: 5} }
	good := &schema.Table{Name: "users", Columns: []schema.Column{
		{Name: "email", Pos: p(2)}, {Name: "password_hash", Pos: p(3), Sensitive: true}, {Name: "token_count", Pos: p(4), NoSensitive: true},
	}}
	if got := checkSensitiveNames(good); got != nil {
		t.Errorf("good: %v", got)
	}
	bad := &schema.Table{Name: "users", Columns: []schema.Column{{Name: "email", Pos: p(2)}, {Name: "password_hash", Pos: p(3)}}}
	want := filledDiags([]diagnostic.Diagnostic{
		{Pos: p(3), Code: schema.CodeSensitiveName, Message: "column password_hash of table users looks sensitive (password) but is marked neither -- @sensitive nor -- @nosensitive"},
	})
	got := checkSensitiveNames(bad)
	if !equalDiags(got, want) || got[0].Level != diagnostic.LevelLint {
		t.Errorf("bad: %v", got)
	}
}
