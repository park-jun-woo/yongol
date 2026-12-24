//ff:func feature=orchestrator type=util control=selection
//ff:what PathMode — manifest가 선언한 계약과 app의 클라이언트 계약에서 features op path를 읽는 방식을 정한다
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// PathMode says how the op paths of the features catalog of the app folder
// dir are read in a project with the manifest m. An app that is a WebSocket
// client (its api/asyncapi.yaml, manifest.Manifest.AsyncClients) receives
// messages beside its own contract, so the form of each path says which it
// belongs to. Every reader of a catalog that knows its manifest.yaml sets
// features.Document.Mode with it.
func PathMode(m *manifest.Manifest, dir string) features.Mode {
	eff := manifest.Resolve(m)
	switch {
	case eff.Mixed(), m.AsyncClients() && asyncClientAt(dir):
		return features.ModeMixed
	case eff.Has(manifest.ControllerOpenCLI):
		return features.ModeCLI
	default:
		return features.ModeHTTP
	}
}
