//ff:func feature=orchestrator type=util control=selection
//ff:what PathMode — manifest가 선언한 계약과 카탈로그의 RECEIVE path에서 features op path를 읽는 방식을 정한다
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// PathMode says how the op paths of catalog are read in a project with the
// manifest m. A WebSocket client (manifest.Manifest.AsyncClients) receives
// messages beside its own contract, so with a message path the form of each
// path says which it belongs to; the path is then compared with the
// AsyncAPI document, and reported when the app has none. Every reader of a catalog that knows its manifest.yaml sets
// features.Document.Mode with it.
func PathMode(m *manifest.Manifest, catalog *features.Document) features.Mode {
	eff := manifest.Resolve(m)
	switch {
	case eff.Mixed(), m.AsyncClients() && receivesMessages(catalog):
		return features.ModeMixed
	case eff.Has(manifest.ControllerOpenCLI):
		return features.ModeCLI
	default:
		return features.ModeHTTP
	}
}
