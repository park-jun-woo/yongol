//ff:func feature=orchestrator type=test control=sequence
//ff:what uniqueQueries 시험 — 앞선 DB가 쓴 이름은 빠지고 MOV-001(validate), 새 이름은 남고 seen에 들어간다, 받은 진단은 앞에 그대로
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUniqueQueries(t *testing.T) {
	first := diagnostic.Pos{File: "dbs/a/models/x/q.sql", Line: 1, Col: 1}
	seen := map[string]diagnostic.Pos{"A": first}
	prior := []diagnostic.Diagnostic{{Code: schema.CodeQuerySyntax}}
	queries := []schema.Query{{Name: "A", Pos: diagnostic.Pos{File: "dbs/b/models/y/q.sql", Line: 4, Col: 1}}, {Name: "B"}}
	out, diags := uniqueQueries(queries, prior, seen)
	if len(out) != 1 || out[0].Name != "B" || len(seen) != 2 {
		t.Fatalf("kept %+v, seen %v", out, seen)
	}
	if len(diags) != 2 || diags[0].Code != schema.CodeQuerySyntax || diags[1].Code != schema.CodeQueryDuplicate || diags[1].Phase != diagnostic.PhaseValidate || diags[1].Level != diagnostic.LevelCheck || diags[1].Pos.Line != 4 {
		t.Fatalf("diagnostics %v", diags)
	}
	if want := "query A is already defined at dbs/a/models/x/q.sql:1:1 (query names are unique across all databases)"; diags[1].Message != want {
		t.Fatalf("message %q", diags[1].Message)
	}
}
