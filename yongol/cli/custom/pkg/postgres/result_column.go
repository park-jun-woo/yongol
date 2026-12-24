//ff:func feature=postgres type=parser control=sequence
//ff:what resultColumn — 결과 항목 하나를 식 원문·별칭·*·열 이름·embed로
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// resultColumn converts one result item. Its expression text runs from
// the item's location to its last token, minus `[AS] alias`. A star at
// the offset of a sqlc.embed call is that embed (marked as taken).
func resultColumn(qf *queryFile, rt *pg.ResTarget) schema.ResultColumn {
	start := int(rt.Location)
	from := qf.tokenAt(start)
	last := qf.resultLast(from)
	if rt.Name != "" {
		last = qf.prevToken(last)
	}
	if last >= 0 && rt.Name != "" && qf.tokens[last].Token == pg.Token_AS {
		last = qf.prevToken(last)
	}
	col := schema.ResultColumn{Expr: qf.spanText(from, last), Alias: rt.Name, Pos: qf.pos(start)}
	columnRefParts(rt.Val.GetColumnRef(), &col)
	if _, embed := qf.embeds[start]; embed && col.Star {
		col.Embed = true
		qf.embeds[start] = true
	}
	return col
}
