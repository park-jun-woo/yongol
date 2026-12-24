//ff:func feature=pgmf type=test control=sequence
//ff:what userTables — 접은 이름과 schema.table 둘 다 찾고, 다른 스키마·빈 이름은 아님
package pgmf

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestUserTables(t *testing.T) {
	byName := map[string][]schema.Table{"users": {{Schema: "public", Name: "users"}, {Schema: "auth", Name: "users"}}}
	if got := userTables(byName, "users"); len(got) != 2 {
		t.Errorf("plain: %+v", got)
	}
	if got := userTables(byName, "auth.users"); len(got) != 1 || got[0].Schema != "auth" {
		t.Errorf("qualified: %+v", got)
	}
	if got := userTables(byName, "other.users"); got != nil {
		t.Errorf("other schema: %+v", got)
	}
	if got := userTables(byName, ""); got != nil {
		t.Errorf("empty: %+v", got)
	}
}
