//ff:func feature=mopg type=test control=sequence
//ff:what stmtRefs — 대상 다음 FROM 순, 대상이 없으면 FROM만
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestStmtRefs(t *testing.T) {
	got := stmtRefs(schema.QueryStmt{Target: &schema.TableRef{Name: "a"}, From: []schema.TableRef{{Name: "b"}}})
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("target: %+v", got)
	}
	if got := stmtRefs(schema.QueryStmt{From: []schema.TableRef{{Name: "b"}}}); len(got) != 1 {
		t.Fatalf("select: %+v", got)
	}
}
