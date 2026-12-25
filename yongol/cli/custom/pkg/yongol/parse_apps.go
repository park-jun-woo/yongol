//ff:func feature=orchestrator type=parser control=sequence
//ff:what parseApp — app 폴더 하나의 features·선언된 계약(OpenAPI/Hurl, OpenCLI)·TANGDOWN과(프런트엔드가 켜졌으면) STML·style.css를 고정 위치에서 읽는다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// parseApp reads the SSOTs of the app folder <specs>/<name>: the features
// catalog (m.Features relative to the app folder), the declared contracts (readContracts),
// services/ (in the language backend.tangdown; nil when unknown), tests/ and,
// when the frontend is on, frontend/ and style.css. The diagnostics go to
// fs.ParseDiagnostics.
func parseApp(fs *Fullstack, name string, m *manifest.Manifest, eff *manifest.Effective) *App {
	dir := filepath.Join(fs.SpecsDir, name)
	at := func(rel string) SSOTPresence { return presenceOf(filepath.Join(dir, filepath.FromSlash(rel))) }
	app := &App{Presences: map[SSOTKind]SSOTPresence{
		KindFeatures: at(eff.Features),
		KindOpenAPI:  SSOTAbsent,
		KindOpenCLI:  SSOTAbsent,
		KindAsyncAPI: SSOTAbsent,
		KindTANGDOWN: at(manifest.AppServicesDir),
		KindHurl:     SSOTAbsent,
		KindSTML:     SSOTAbsent,
		KindStyle:    SSOTAbsent,
	}}
	feats, diags := features.ParseDir(dir, m.Features)
	app.Features = feats
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)

	// The flows say whether the app is a client of api/asyncapi.yaml.
	services, serviceDiags := parseServices(dir, m)
	app.Services = services
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, app.readContracts(fs.SpecsDir, name, m, eff)...)
	if feats != nil {
		feats.Mode = PathMode(m, feats)
	}
	// Hurl tests call the OpenAPI operations of the app.
	if eff.Has(manifest.ControllerOpenAPI) && (!eff.Mixed() || app.Opens(features.DoorHTTP)) {
		app.Presences[KindHurl] = at(manifest.AppTestsDir)
	}

	fs.ParseDiagnostics = append(fs.ParseDiagnostics, serviceDiags...)

	app.HurlFiles, diags = parseHurl(dir, app.Presences[KindHurl])
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)

	// In mixed projects only apps with an OpenAPI contract generate a site.
	if !eff.Frontend || (eff.Mixed() && app.Presences[KindOpenAPI] == SSOTAbsent) {
		return app
	}
	site, sds := stml.ParseDir(filepath.Join(dir, manifest.AppFrontendDir))
	app.Frontend = site
	app.Presences[KindSTML] = at(manifest.AppFrontendDir)
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, sds...)

	app.Style, diags = parseStyle(dir)
	app.Presences[KindStyle] = at(manifest.AppStyle)
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)
	return app
}
