//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what sqlScan.numberTarget — $k의 꼴(모든 자리가 묶였고 같은 꼴일 때만, 아니면 모름)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// numberTarget returns the target kind of parameter $k: known only when
// every occurrence of $k is in a context that types it (a use) and every
// use gives the same known kind.
func (s *sqlScan) numberTarget(k int, q *schema.Query, tables []schema.Table) targetKind {
	var out targetKind
	n := 0
	for _, u := range s.Uses {
		if u.Number != k {
			continue
		}
		t := useTarget(u, q, tables, s.Opaque)
		if t == targetUnknown || (n > 0 && t != out) {
			return targetUnknown
		}
		out, n = t, n+1
	}
	if n != s.Refs[k] {
		return targetUnknown
	}
	return out
}
