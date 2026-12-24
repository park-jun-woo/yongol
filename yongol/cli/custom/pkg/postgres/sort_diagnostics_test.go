//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sortDiagnostics — 파일·줄·열·코드·메시지 순으로 제자리 정렬한다(줄·열은 문자열이 아닌 수로 비교)
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSortDiagnostics(t *testing.T) {
	d := func(file string, line, col int, code, msg string) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: file, Line: line, Col: col}, Code: code, Message: msg}
	}
	want := []diagnostic.Diagnostic{
		d("a.sql", 2, 1, schema.CodeSyntax, "x"),
		d("a.sql", 10, 1, schema.CodeSyntax, "x"), // 10 after 2: numeric, not lexical
		d("a.sql", 10, 3, schema.CodeSyntax, "x"),
		d("a.sql", 10, 12, schema.CodeSyntax, "x"),
		d("a.sql", 10, 12, schema.CodeUnknownColumn, "x"), // PGP-002 < PGV-002
		d("a.sql", 10, 12, schema.CodeUnknownColumn, "y"),
		d("b.sql", 1, 1, schema.CodeRead, "a"),
	}
	in := []diagnostic.Diagnostic{want[6], want[5], want[3], want[1], want[4], want[0], want[2]}
	got := sortDiagnostics(in)
	if len(got) != len(want) || &got[0] != &in[0] {
		t.Fatalf("got %d diagnostics (in place: %v)", len(got), &got[0] == &in[0])
	}
	for i := range want {
		if !diagnostic.Equal(got[i], want[i]) {
			t.Errorf("[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	if sortDiagnostics(nil) != nil {
		t.Error("nil input should stay nil")
	}
}
