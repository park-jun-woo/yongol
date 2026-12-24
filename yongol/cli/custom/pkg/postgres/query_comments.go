//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what queryComments — 문장 영역(앞 ; 뒤부터 문장 끝까지)의 name 주석 밖 주석을 모은다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryComments returns the comments from regionStart to end, name
// comments excepted, in source order.
func queryComments(qf *queryFile, regionStart, end int) []schema.Comment {
	var out []schema.Comment
	for i, t := range qf.tokens {
		if !isComment(t) || qf.headers[i] || int(t.Start) < regionStart || int(t.Start) >= end {
			continue
		}
		out = append(out, schema.Comment{Text: qf.text[t.Start:t.End], Pos: qf.pos(int(t.Start))})
	}
	return out
}
