//ff:func feature=generate type=generator control=sequence
//ff:what generateEntries — 진입점: 명령만이면 app마다 cmd/<binary>/main.go, 서버만이면 cmd/main.go, 둘 다면 명령과 명령이 띄우는 internal/serve
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// generateEntries writes the entry points of the declared contracts: a
// command per app with an OpenCLI document (generateCLI), and the servers
// with what they run (generateServer), as cmd/main.go (generateMain) or,
// beside commands, as the package internal/serve (generateServe).
func generateEntries(backend, module string, m *manifest.Manifest, eff *manifest.Effective, apps []backendApp, db bool) error {
	if eff.Only(manifest.ControllerOpenCLI) {
		return generateCLI(backend, module, apps, db, m, nil)
	}
	server, err := generateServer(backend, module, m, apps, db, eff.Serves())
	if err != nil {
		return err
	}
	if !eff.Serves() {
		return generateMain(backend, server)
	}
	if err := generateCLI(backend, module, cliApps(apps), db, m, &server); err != nil {
		return err
	}
	return generateServe(backend, server)
}
