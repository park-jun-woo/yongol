//ff:func feature=tgmo type=util control=iteration dimension=2
//ff:what keyWriters — 문서의 맥락 최상위 키마다 그 키에 쓰는 do들(모델 결과를 통째로 쓰면 그 쿼리, 그 밖의 쓰기는 nil)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// keyWriters returns, for every top-level context key a do output of d
// writes, one entry per write: the model query when a yongol/model do of
// a known query writes its result to the key itself, nil for any other
// write (another function, an unknown query, a sub key).
func keyWriters(d document) map[string][]*schema.Query {
	out := map[string][]*schema.Query{}
	for _, c := range d.Calls {
		for _, o := range c.Exec.Outputs {
			var q *schema.Query
			if c.Query != nil && o.Name == "result" && o.Sub == "" && writesResult(c.Query.Cmd) {
				q = c.Query
			}
			out[o.Key] = append(out[o.Key], q)
		}
	}
	return out
}
