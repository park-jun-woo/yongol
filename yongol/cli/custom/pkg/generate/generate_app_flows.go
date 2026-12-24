//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAppFlows — app마다 TANGDOWN services를 internal/tangdown/<app 패키지>에 생성하고 흐름·구독을 채운다(트랜잭션은 그 app의 features로)
package generate

import (
	"path/filepath"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// generateAppFlows generates the TANGDOWN documents of every app of apps,
// read from <specs>/<app>/services, under internal/tangdown/<pkg> of backend
// (generateFlows), and fills each app's Flows and Subs (subscribesFor). A
// flow runs in a transaction when there is a database (db), it calls a
// writing query (writes) and the app's features entry does not say
// transaction: false. A flow that runs the servers (tangdown.Set.ServingOps)
// opens none, nor does one that takes the frames of a client
// (FramingOps): it would stay open as long as they do. A flow that calls a do
// of yongol/mfa that changes the enrollment counts as writing, but one that
// checks a code (Verify, UseBackupCode) opens none: the rejection of a wrong
// code would roll its count of tries back. It returns whether any generated code imports the
// tangdown runtime. Each flow carries its own diagnostic catalog, and apps
// declaring diagnostics also get a Markdown manual alongside backend.
func generateAppFlows(apps []backendApp, specs, backend, module string, db bool, writes map[string]bool) (bool, error) {
	needsTangdown := false
	for i := range apps {
		a := &apps[i]
		txOff := txOffOps(a.App.Features)
		var serving, framing, tries, stores map[string]bool
		if a.App.Services != nil {
			serving = a.App.Services.ServingOps()
			framing = a.App.Services.FramingOps()
			tries = a.App.Services.MFAOps("Verify", "UseBackupCode")
			stores = a.App.Services.MFAOps("Start", "Confirm", "RegenerateBackupCodes", "Disable")
		}
		tx := func(doc *ast.Document, ep ast.Endpoint) bool {
			return db && !txOff[ep.Name] && !serving[ep.Name] && !framing[ep.Name] && !tries[ep.Name] && (stores[ep.Name] || callsWrite(doc, ep, writes))
		}
		flows, needs, err := generateFlows(a.App.Services, filepath.Join(specs, a.Name, "services"), backend, module, a.Pkg, tx)
		if err != nil {
			return false, err
		}
		a.Flows, a.Subs = flows, subscribesFor(a.App.Features, a.Pkg)
		if err := generateDiagnostics(*a, filepath.Dir(backend)); err != nil {
			return false, err
		}
		needsTangdown = needsTangdown || needs
	}
	return needsTangdown, nil
}
