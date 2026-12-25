//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditDocumentInputs — run·시스템 실행 앞의 do가 저장하는 열은 남기고 뒤의 do가 저장하는 열은 뺀다
package cli

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestAuditDocumentInputs(t *testing.T) {
	const ddl = "CREATE TABLE notes (id bigint PRIMARY KEY, name text NOT NULL, body text NOT NULL);\n"
	const queries = "-- name: SetName :exec\nUPDATE notes SET name = @name WHERE id = 1;\n\n-- name: SetBody :exec\nUPDATE notes SET body = @body WHERE id = 1;\n"
	const name = "{name: 맥락[\"request\"][\"a\"]} 로 `모델`.`SetName` 한다\n"
	const body = "{body: 맥락[\"request\"][\"b\"]} 로 `모델`.`SetBody` 한다\n"
	run := ast.Exec{Kind: ast.RunExec, Case: "사안"}
	for _, c := range []struct {
		name, do string
		run      int // where to put run, which no body statement parses to; -1 for none
		want     []string
	}{
		{"no run", "  1. " + name + "  2. " + body, -1, []string{"body", "name"}},
		{"run first", "  1. " + name + "  2. " + body, 0, nil},
		{"run between", "  1. " + name + "  2. " + body, 1, []string{"name"}},
		{"run last", "  1. " + name + "  2. " + body, 2, []string{"body", "name"}},
		{"system between", "  1. " + name + "  2. `남`.`검사` 시스템을 실행한다\n  3. " + body, -1, []string{"name"}},
	} {
		fs := auditFixture(t, ddl, queries, c.do)
		end := &fs.Apps["shop"].Services.Docs[0].AST.Provides[0]
		if c.run >= 0 {
			end.Execs = slices.Insert(end.Execs, c.run, run)
		}
		var got []string
		for _, in := range auditInputs(fs) {
			got = append(got, in.Column)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
