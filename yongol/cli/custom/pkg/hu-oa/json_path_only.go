//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what jsonPathOnly — 질의 중 jsonpath 종류만 남긴다
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// jsonPathOnly keeps the queries of type jsonpath, in order.
func jsonPathOnly(qs []hurl.Query) []hurl.Query {
	var out []hurl.Query
	for _, q := range qs {
		if q.Type == "jsonpath" {
			out = append(out, q)
		}
	}
	return out
}
