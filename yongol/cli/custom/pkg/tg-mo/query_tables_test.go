//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what queryTables — 모든 DB의 쿼리 포인터(슬라이스 안)마다 그 DB의 DDL 테이블, DDL 없는 DB는 nil
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryTables(t *testing.T) {
	queries := map[string][]schema.Query{
		"main":  {{Name: "A"}, {Name: "B"}},
		"audit": {{Name: "C"}},
		"bare":  {{Name: "D"}},
	}
	tables := map[string][]schema.Table{
		"main":  {{Schema: "public", Name: "users"}},
		"audit": {{Schema: "public", Name: "logs"}, {Schema: "public", Name: "events"}},
	}
	got := queryTables(queries, tables)
	if len(got) != 4 {
		t.Fatalf("entries: %d", len(got))
	}
	for _, c := range []struct {
		db string
		i  int
	}{{"main", 0}, {"main", 1}, {"audit", 0}, {"bare", 0}} {
		ts, ok := got[&queries[c.db][c.i]]
		if !ok || len(ts) != len(tables[c.db]) || (len(ts) > 0 && &ts[0] != &tables[c.db][0]) {
			t.Errorf("%s %d: tables %v (present %v), want %v", c.db, c.i, ts, ok, tables[c.db])
		}
	}
	if len(queryTables(nil, tables)) != 0 {
		t.Error("no queries")
	}
}
