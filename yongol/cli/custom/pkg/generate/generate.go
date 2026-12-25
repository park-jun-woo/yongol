//ff:func feature=generate type=generator control=sequence
//ff:what Generate — 사용자 코드 복사 후 선언한 계약에 맞춰 Cobra 명령과 Gin 백엔드·웹·모바일 산출물을 생성한다
package generate

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// Generate writes into arts: the shared user Go code <specs>/internal/**
// (Go sources, README.md and declared embed assets) copied to <arts>/backend/internal/**. OpenCLI generates a Cobra
// entry point for each app. Apps declaring operation diagnostics also get
// a <binary>-manual.md (OpenCLI) or <app>-manual.md (OpenAPI) under arts.
// A project with both contracts gets both, the servers as a package its
// commands run (generateBackend).
// OpenAPI includes every app's Hurl tests
// mirrored to <arts>/tests/<app>, the React app of every app with a site in
// <arts>/frontend/<app> (generateFrontend) and, when the manifest names a
// backend module, the one Go gin backend with a route group per app in
// <arts>/backend (generateBackend). An app whose manifest block declares
// mobile gets a project per target in <arts>/android/<app> and
// <arts>/ios/<app> (generateMobile); a contract they cannot honour is an
// error before the first file is written. It overwrites and never removes; yongl
// gen removes ARTS before calling it (clearArts), so the tangdown generator
// never sees a half-written backend. fs must have passed yongl check.
func Generate(fs *yongol.Fullstack, arts string) error {
	if err := checkAuthPackages(fs); err != nil {
		return err
	}
	eff := manifest.Resolve(&manifest.Manifest{})
	if fs.Manifest != nil && fs.Manifest.Manifest != nil {
		eff = manifest.Resolve(fs.Manifest.Manifest)
	}
	mobiles, err := mobileOutputs(fs, eff)
	if err != nil {
		return err
	}
	backend := filepath.Join(arts, "backend")
	if err := copyTree(filepath.Join(fs.SpecsDir, "internal"), filepath.Join(backend, "internal")); err != nil {
		return err
	}
	if eff.Has(manifest.ControllerOpenAPI) {
		if _, err := mirrorTests(fs.SpecsDir, arts, hurlApps(fs, eff)); err != nil {
			return err
		}
		if err := generateFrontend(fs, arts); err != nil {
			return err
		}
	}
	if err := generateMobile(mobiles, arts); err != nil {
		return err
	}
	if fs.Manifest == nil || fs.Manifest.Manifest == nil || fs.Manifest.Manifest.Backend.Module == "" {
		return nil
	}
	return generateBackend(fs, backend)
}
