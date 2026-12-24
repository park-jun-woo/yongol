//ff:func feature=ftmf type=util control=sequence
//ff:what limited — op가 rate_limit 키가 될 수 있는지: 복합에서는 HTTP path를 가진 op만
package ftmf

import "github.com/park-jun-woo/yongol/pkg/features"

// limited reports whether a rate limit keyed by op of f can apply. The
// limiter counts HTTP requests, so with several contracts an op needs an
// HTTP path; with one, every op counts as it always did.
func limited(f *features.Document, op features.Op) bool {
	_, routed := f.PathAt(op, features.DoorHTTP)
	return routed || f.Mode != features.ModeMixed
}
