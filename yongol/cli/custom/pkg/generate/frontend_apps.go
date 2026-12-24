//ff:func feature=generate type=util control=iteration dimension=1
//ff:what frontendApps — React 앱을 만들 app들(STML 사이트와 OpenAPI 문서가 있는 것, 이름 순)
package generate

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// frontendApps lists, in name order, the apps of fs that get a React app:
// those with an STML site and an OpenAPI document.
func frontendApps(fs *yongol.Fullstack) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(fs.Apps)) {
		a := fs.Apps[name]
		if a != nil && a.Frontend != nil && a.OpenAPI != nil && a.OpenAPI.T != nil {
			out = append(out, name)
		}
	}
	return out
}
