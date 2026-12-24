//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what queryParams — [start, end) 안에서 시작하는 매개변수 표기만 원문 순으로, sqlc.embed는 빼고 꼴·이름·번호·원문·위치를 적는다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestQueryParams(t *testing.T) {
	sql := "SELECT $2, sqlc.embed(u), @a, sqlc.arg('b') FROM u WHERE x = sqlc.narg(c) AND y IN (sqlc.slice(\"D\"));\n" +
		"SELECT @e;"
	qf, _ := testQueryFile(t, sql)
	p := func(line, col int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: line, Col: col} }
	all := []schema.QueryParam{
		{Style: schema.ParamPositional, Number: 2, Text: "$2", Pos: p(1, 8)},
		{Style: schema.ParamAt, Name: "a", Text: "@a", Pos: p(1, 27)},
		{Style: schema.ParamArg, Name: "b", Quoted: true, Text: "sqlc.arg('b')", Pos: p(1, 31)},
		{Style: schema.ParamNarg, Name: "c", Text: "sqlc.narg(c)", Pos: p(1, 62)},
		{Style: schema.ParamSlice, Name: "D", Quoted: true, Text: "sqlc.slice(\"D\")", Pos: p(1, 85)},
		{Style: schema.ParamAt, Name: "e", Text: "@e", Pos: p(2, 8)},
	}
	cases := []struct {
		name       string
		start, end int
		want       []schema.QueryParam
	}{
		{"first statement", 0, 101, all[:5]},
		{"start after $2", 8, 101, all[1:5]},
		{"end before narg", 0, 61, all[:3]},
		{"second statement", 102, len(sql), all[5:]},
		{"empty range", 10, 10, nil},
	}
	for _, tc := range cases {
		if got := queryParams(qf, tc.start, tc.end); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
