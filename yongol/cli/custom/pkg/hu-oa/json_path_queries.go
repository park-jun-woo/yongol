//ff:func feature=huoa type=util control=iteration dimension=2
//ff:what jsonPathQueries — 응답 [Captures]·[Asserts]의 jsonpath 질의 전부(원본 순서)
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// jsonPathQueries returns the jsonpath queries of the [Captures] and
// [Asserts] sections of r, in source order.
func jsonPathQueries(r *hurl.Response) []hurl.Query {
	var out []hurl.Query
	for _, s := range r.Sections {
		for _, c := range s.Captures {
			out = append(out, c.Query)
		}
		for _, a := range s.Asserts {
			out = append(out, a.Query)
		}
	}
	return jsonPathOnly(out)
}
