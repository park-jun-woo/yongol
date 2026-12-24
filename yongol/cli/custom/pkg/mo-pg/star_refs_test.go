//ff:func feature=mopg type=test control=sequence
//ff:what starRefs — *는 문장 테이블 전부, t.*는 t 하나, 모르는 t는 없음
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestStarRefs(t *testing.T) {
	st := schema.QueryStmt{From: []schema.TableRef{{Name: "users", Alias: "u"}, {Name: "posts"}}}
	if got := starRefs(st, schema.ResultColumn{Star: true}); len(got) != 2 {
		t.Errorf("all: %+v", got)
	}
	if got := starRefs(st, schema.ResultColumn{Star: true, Table: "u"}); len(got) != 1 || got[0].Name != "users" {
		t.Errorf("qualified: %+v", got)
	}
	if got := starRefs(st, schema.ResultColumn{Star: true, Table: "x"}); got != nil {
		t.Errorf("unknown: %+v", got)
	}
}
