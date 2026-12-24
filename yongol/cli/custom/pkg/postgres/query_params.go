//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what queryParams — 문장 구간 안의 매개변수 표기를 원문 순으로 QueryParam으로
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryParams returns the parameters written between start and end.
func queryParams(qf *queryFile, start, end int) []schema.QueryParam {
	var out []schema.QueryParam
	for _, r := range qf.refs {
		if r.embed || r.start < start || r.start >= end {
			continue
		}
		out = append(out, schema.QueryParam{Style: r.style, Name: r.name, Quoted: r.quoted, Number: r.number,
			Text: qf.text[r.start:r.end], Pos: qf.pos(r.start)})
	}
	return out
}
