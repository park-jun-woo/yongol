//ff:func feature=postgres type=test control=sequence
//ff:what collectField — 스칼라·map 필드는 건너뛰고, 메시지 목록과 메시지 필드는 내려가 RangeVar를 모은다
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestCollectField(t *testing.T) {
	tree, err := pg.Parse("SELECT 1 FROM a, b WHERE x IN (SELECT 1 FROM c) LIMIT 1")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	m := tree.Stmts[0].Stmt.GetSelectStmt().ProtoReflect()
	fields := m.Descriptor().Fields()
	var rvs []*pg.RangeVar
	names := func() []string {
		var out []string
		for _, rv := range rvs {
			out = append(out, rv.Relname)
		}
		return out
	}

	// Scalar (enum) field: no node.
	fd := fields.ByName("limit_option")
	collectField(fd, m.Get(fd), &rvs)
	if len(rvs) != 0 {
		t.Errorf("scalar: got %v", names())
	}

	// List of messages.
	fd = fields.ByName("from_clause")
	collectField(fd, m.Get(fd), &rvs)
	if !slices.Equal(names(), []string{"a", "b"}) {
		t.Errorf("list: got %v", names())
	}

	// Single message.
	fd = fields.ByName("where_clause")
	collectField(fd, m.Get(fd), &rvs)
	if !slices.Equal(names(), []string{"a", "b", "c"}) {
		t.Errorf("message: got %v", names())
	}

	// Map field. No node of the Parse tree has one; the only map in the
	// pg_query protobuf is SummaryResult.aliases (map<string, string>).
	sum := (&pg.SummaryResult{Aliases: map[string]string{"x": "y"}}).ProtoReflect()
	fd = sum.Descriptor().Fields().ByName("aliases")
	collectField(fd, sum.Get(fd), &rvs)
	if len(rvs) != 3 {
		t.Errorf("map: got %v", names())
	}
}
