//ff:func feature=generate type=util control=sequence
//ff:what hurlApps — Hurl 시험을 복사할 app 이름들(이름 순). 계약이 여럿이면 OpenAPI 계약이 있는 app만
package generate

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// hurlApps lists, in name order, the apps whose Hurl tests go to the
// artifacts: every app, or, with several contracts, those with an OpenAPI
// document (only their tests are read and checked).
func hurlApps(fs *yongol.Fullstack, eff *manifest.Effective) []string {
	names := slices.Sorted(maps.Keys(fs.Apps))
	if !eff.Mixed() {
		return names
	}
	return slices.DeleteFunc(names, func(name string) bool {
		return fs.Apps[name] == nil || fs.Apps[name].OpenAPI == nil
	})
}
