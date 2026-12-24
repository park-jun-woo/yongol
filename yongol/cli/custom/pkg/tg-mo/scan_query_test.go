//ff:func feature=tgmo type=test control=sequence
//ff:what scanQuery — 이름 매개변수를 $k로 바꿔 파싱하고 묶임·번호별 횟수·이름 목록을 돌려주며, $N 쿼리나 파싱 실패는 거짓
package tgmo

import (
	"cmp"
	"maps"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestScanQuery(t *testing.T) {
	q := parseQueries(t, "dbs/main/models/x/q.sql", "-- name: Q :many\nSELECT a FROM t\nWHERE id = @id AND b = sqlc.arg(b) AND c > @id\nLIMIT sqlc.arg(n);\n")[0]
	s, names, ok := scanQuery(&q)
	if !ok {
		t.Fatal("not ok")
	}
	if !slices.Equal(names, []string{"id", "b", "n"}) {
		t.Errorf("names: %v", names)
	}
	if !maps.Equal(s.Refs, map[int]int{1: 2, 2: 1, 3: 1}) {
		t.Errorf("refs: %v", s.Refs)
	}
	want := []paramUse{{Number: 1, Column: "id"}, {Number: 2, Column: "b"}, {Number: 1, Column: "c"}, {Number: 3, Fixed: true, Kind: targetInteger}}
	byNumber := func(a, b paramUse) int {
		return cmp.Or(cmp.Compare(a.Number, b.Number), cmp.Compare(a.Column, b.Column))
	}
	got := slices.Clone(s.Uses)
	slices.SortFunc(got, byNumber)
	slices.SortFunc(want, byNumber)
	if !slices.Equal(got, want) || s.Opaque {
		t.Errorf("scan: %+v", s)
	}
	opaque := parseQueries(t, "dbs/main/models/x/q.sql", "-- name: Q :many\nWITH c AS (SELECT 1) SELECT * FROM c;\n")[0]
	if s, _, ok := scanQuery(&opaque); !ok || !s.Opaque {
		t.Errorf("with: %+v %v", s, ok)
	}
	positional := parseQueries(t, "dbs/main/models/x/q.sql", "-- name: Q :one\nSELECT a FROM t WHERE id = $1;\n")[0]
	if s, names, ok := scanQuery(&positional); ok || s != nil || names != nil {
		t.Errorf("positional: %+v %v %v", s, names, ok)
	}
	if s, names, ok := scanQuery(&schema.Query{SQL: "SELEC a FROM"}); ok || s != nil || names != nil {
		t.Errorf("parse failure: %+v %v %v", s, names, ok)
	}
}
