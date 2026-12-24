//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateCLI — app별 OpenCLI 명령과 TANGDOWN 업무로 Cobra 진입점을 생성한다. 서버도 있는 프로젝트면 server의 설정을 함께 넣는다.
package generate

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// generateCLI writes cmd/<binary>/main.go for every app of apps. server
// holds the values of the project's servers, nil in a project of commands
// alone.
func generateCLI(backend, module string, apps []backendApp, db bool, m *manifest.Manifest, server *mainData) error {
	for _, app := range apps {
		doc := app.App.OpenCLI
		binary := doc.Info.Binary
		if !filepath.IsLocal(binary) || filepath.Base(binary) != binary || binary == "." {
			return fmt.Errorf("%s: invalid OpenCLI binary %q", doc.Path, binary)
		}
		data, err := cliBindings(app, module, db)
		if err != nil {
			return err
		}
		data.LocalFileRoot = mainFor(m, module, db, nil, nil, false, nil, nil).LocalFileRoot
		data.Server = server
		data.Serves = server != nil && usesServe(app.App.Services)
		data.Dials = app.dials()
		data.MemorySession = m.Session != nil && m.Session.Backend == "memory"
		if err := renderTemplate("cli.go.tmpl", filepath.Join(backend, "cmd", binary, "main.go"), data); err != nil {
			return err
		}
	}
	return nil
}
