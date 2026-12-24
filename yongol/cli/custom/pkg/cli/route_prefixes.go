//ff:func feature=cli type=util control=iteration dimension=1
//ff:what routePrefixes — app 이름 → manifest route_prefix(접두사가 있는 app만)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func routePrefixes(fs *yongol.Fullstack) map[string]string {
	out := map[string]string{}
	if fs.Manifest == nil || fs.Manifest.Manifest == nil {
		return out
	}
	eff := manifest.Resolve(fs.Manifest.Manifest)
	for name := range fs.Apps {
		if p := eff.App(name).RoutePrefix; p != "" {
			out[name] = p
		}
	}
	return out
}
