//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what indexParts — 키마다 열 이름과 괄호 안 원문(주석 제외)을 짝짓고 목록을 닫은 토큰 번호를 돌려주며, 여는 괄호가 없으면 빈 목록
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestIndexParts(t *testing.T) {
	noParen := &pg.IndexStmt{Relation: &pg.RangeVar{Relname: "t", Location: 23},
		IndexParams: []*pg.Node{{Node: &pg.Node_IndexElem{IndexElem: &pg.IndexElem{Name: "a"}}}}}
	cases := []struct {
		name, sql string
		s         *pg.IndexStmt // used instead of the parsed statement when set
		want      []schema.IndexPart
		wantStop  int
	}{
		// tokens: CREATE INDEX ix ON "T" /*(x)*/ ( a /*c*/ , lower ( b , 'x,y' ) , c DESC NULLS LAST ) ...
		{"columns and expressions", "CREATE INDEX ix ON \"T\" /* (x) */ (a /* c */, lower(b, 'x,y'), c DESC NULLS LAST) WHERE (a > 0)", nil,
			[]schema.IndexPart{{Column: "a", Source: "a"}, {Source: "lower(b, 'x,y')"}, {Column: "c", Source: "c DESC NULLS LAST"}}, 21},
		// hand-built: the statement has a key but the source has no "(" (6 tokens)
		{"no parenthesis", "ALTER INDEX ix RENAME TO t", noParen, []schema.IndexPart{}, 6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			s := map[bool]*pg.IndexStmt{true: tc.s, false: raw.Stmt.GetIndexStmt()}[tc.s != nil]
			parts, stop := indexParts(f, s)
			if !slices.Equal(parts, tc.want) || parts == nil || stop != tc.wantStop || stop < len(f.tokens) && f.tokens[stop].Token != pg.Token_ASCII_41 {
				t.Errorf("parts=%+v stop=%d of %d tokens", parts, stop, len(f.tokens))
			}
		})
	}
}
