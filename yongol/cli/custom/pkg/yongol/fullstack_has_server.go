//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what Fullstack.hasServer — 실제 서버가 있는지: openapi를 선언했거나, ws 문을 연 app의 AsyncAPI 문서가 서버이거나 깨졌다(바깥 중개자 선언은 서버가 아니다)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// hasServer reports whether the project has a server: it declares OpenAPI,
// or an app has an AsyncAPI document that is a WebSocket server. A document
// that did not parse counts, so its own diagnostics are not joined by one
// about yongol/serve. A client document declares someone else's server.
func (fs *Fullstack) hasServer(eff *manifest.Effective) bool {
	if eff.Has(manifest.ControllerOpenAPI) {
		return true
	}
	for _, a := range fs.Apps {
		if a.Opens(features.DoorWS) && (a.AsyncAPI == nil || a.AsyncAPI.IsServer()) {
			return true
		}
	}
	return false
}
