//ff:func feature=orchestrator type=util control=iteration dimension=2
//ff:what receivesMessages — 카탈로그에 RECEIVE path를 가진 op가 있는지
package yongol

import "github.com/park-jun-woo/yongol/pkg/features"

// receivesMessages reports whether an op of catalog has a message path.
func receivesMessages(catalog *features.Document) bool {
	if catalog == nil {
		return false
	}
	mixed := *catalog
	mixed.Mode = features.ModeMixed
	for _, f := range catalog.Features {
		for _, op := range f.Ops {
			if _, ok := mixed.PathAt(op, features.DoorWS); ok {
				return true
			}
		}
	}
	return false
}
