//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what queryComments — [regionStart, end) 안의 주석을 원문 순으로, 읽은 name 주석과 비주석 토큰은 뺀다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestQueryComments(t *testing.T) {
	sql := "-- name: A :one\n" + // 0..15
		"/* lead */\n" + // 16..26
		"SELECT 1 -- in\n" + // 27..41
		";\n" + // 42
		"-- after\n" + // 44
		"SELECT 2;"
	qf, _ := testQueryFile(t, sql)
	qf.headers[0] = true // the name comment has been read
	lead := schema.Comment{Text: "/* lead */", Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 1}}
	in := schema.Comment{Text: "-- in", Pos: diagnostic.Pos{File: "t.sql", Line: 3, Col: 10}}
	after := schema.Comment{Text: "-- after", Pos: diagnostic.Pos{File: "t.sql", Line: 5, Col: 1}}
	cases := []struct {
		name             string
		regionStart, end int
		want             []schema.Comment
	}{
		{"whole first statement", 0, 42, []schema.Comment{lead, in}},
		{"region starts after lead", 17, 42, []schema.Comment{in}},
		{"end before inner comment", 0, 36, []schema.Comment{lead}},
		{"second region", 43, len(sql), []schema.Comment{after}},
	}
	for _, tc := range cases {
		if got := queryComments(qf, tc.regionStart, tc.end); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
	qf.headers[0] = false
	if got := queryComments(qf, 0, 1); len(got) != 1 || got[0].Text != "-- name: A :one" {
		t.Errorf("unread name comment: got %+v", got)
	}
}
