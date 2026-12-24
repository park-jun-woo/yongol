//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what parseQuerySources — 파일마다 쿼리·진단을 순서대로 모으고, 다른 파일의 같은 이름 쿼리는 빼며 중복 진단을 끝에 붙이는지
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseQuerySources(t *testing.T) {
	srcs := []source{
		{path: "a.sql", src: []byte("-- name: A :one\nSELECT 1;\nSELECT 2;\n")},
		{path: "b.sql", src: []byte("-- name: B :many\nSELECT 3 LIMIT 1;\n-- name: A :exec\nSELECT 4;\n")},
	}
	queries, diags := parseQuerySources(srcs)
	got := []string{}
	for _, q := range queries {
		got = append(got, q.Name+" "+string(q.Cmd)+" "+q.Pos.File+" "+q.SQL)
	}
	if want := []string{"A one a.sql SELECT 1", "B many b.sql SELECT 3 LIMIT 1"}; !slices.Equal(got, want) {
		t.Errorf("queries %q, want %q", got, want)
	}
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "a.sql", Line: 3, Col: 1}, Code: schema.CodeQueryNoName,
			Message: `statement after query A has no "-- name: <Name> :<kind>" comment: a name covers one statement, and sqlc skips this one`},
		{Pos: diagnostic.Pos{File: "b.sql", Line: 3, Col: 1}, Code: schema.CodeQueryDuplicate,
			Message: "query A is already defined at a.sql:1:1"},
	}
	if !equalDiags(diags, filledDiags(want)) {
		t.Errorf("diags:\n%+v\nwant\n%+v", diags, want)
	}

	if queries, diags := parseQuerySources(nil); queries != nil || diags != nil {
		t.Errorf("no sources: (%v, %v)", queries, diags)
	}
}
