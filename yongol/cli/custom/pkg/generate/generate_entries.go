//ff:func feature=generate type=generator control=sequence
//ff:what generateEntries — 진입점: 명령만이면 app마다 cmd/<binary>/main.go, HTTP 서버만이면 cmd/main.go, 둘 다면 명령과 명령이 띄우는 internal/serve. WebSocket 서버가 있으면 명령이 없어도 cmd/main.go가 internal/serve를 띄운다
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// generateEntries writes the entry points of the declared contracts: a
// command per app with an OpenCLI document (generateCLI), and the servers
// with what they run (generateServer). An HTTP server alone is cmd/main.go
// (generateMain); beside commands or with a WebSocket server the servers
// are the package internal/serve (generateServe), which a command runs or,
// without commands, cmd/main.go (generateMainServe). A project whose
// AsyncAPI documents are all of clients has no server for them; its
// commands still end on SIGTERM like those of every mixed project.
func generateEntries(backend, module string, m *manifest.Manifest, eff *manifest.Effective, apps []backendApp, db bool) error {
	if eff.Only(manifest.ControllerOpenCLI) {
		return generateCLI(backend, module, apps, db, m, nil)
	}
	commands, sockets := cliApps(apps), wsApps(apps)
	if len(httpApps(apps))+len(sockets) == 0 {
		none := mainFor(m, module, db, authFor(m, nil, module), nil, false, nil, nil)
		return generateCLI(backend, module, commands, db, m, &none)
	}
	packaged := eff.Serves() || len(sockets) > 0
	server, err := generateServer(backend, module, m, apps, db, packaged)
	if err != nil {
		return err
	}
	if !packaged {
		return generateMain(backend, server)
	}
	if err := generateServe(backend, server); err != nil {
		return err
	}
	if !eff.Serves() {
		return generateMainServe(backend, server)
	}
	return generateCLI(backend, module, commands, db, m, &server)
}
