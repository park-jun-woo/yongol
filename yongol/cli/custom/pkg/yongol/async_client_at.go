//ff:func feature=orchestrator type=accessor control=sequence
//ff:what AsyncClientAt — app 폴더가 바깥 WebSocket 서버의 클라이언트인지. services/를 읽어 dialsAsync로 정한다
package yongol

import "github.com/park-jun-woo/yongol/pkg/manifest"

// AsyncClientAt reports whether the api/asyncapi.yaml of the app folder dir
// in a project with the manifest m is read as the contract of a client. An
// app that does not use it as one keeps the document to itself.
func AsyncClientAt(m *manifest.Manifest, dir string) bool {
	if !m.AsyncClients() {
		return false
	}
	services, _ := parseServices(dir, m)
	return dialsAsync(services)
}
