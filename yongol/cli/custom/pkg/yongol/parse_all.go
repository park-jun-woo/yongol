//ff:func feature=orchestrator type=parser control=sequence
//ff:what ParseAll — specs 루트에서 공용 SSOT(manifest, dbs/, internal/)와 app 폴더마다 SSOT를 읽어 Fullstack을 채운다(검사는 하지 않는다)
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseAll reads every SSOT of the specs directory specsDir (the directory
// holding manifest.yaml) into one Fullstack: the shared manifest.yaml,
// dbs/ (one folder per database: DDL and models/) and the user Go code
// under internal/, then every app folder specs/<app>/ (manifest.AppDirs)
// with its features catalog, OpenAPI or OpenCLI, STML, TANGDOWN, Hurl and style sheet at
// their fixed places (parseApp). A manifest that does not parse is read as
// empty (the defaults), as the single-SSOT checks do. When a command
// starts the servers (Fullstack.hasServer), Custom also holds the
// built-in package yongol/serve, and with backend.auth.api_key and a server
// yongol/apikey, and with two-factor login on yongol/mfa. Style and STML are
// read only when the frontend is on. Every parse diagnostic is kept in
// ParseDiagnostics; the single-SSOT checks are not run here.
func ParseAll(specsDir string) *Fullstack {
	fs := &Fullstack{SpecsDir: specsDir}
	doc, diags := manifest.ParseDir(specsDir)
	fs.Manifest = doc
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, diags...)
	m := declared(doc, diags)
	eff := manifest.Resolve(m)
	fs.Presences = sharedPresences(specsDir)
	fs.Databases = parseDatabases(fs)

	pkgs, customDiags := custom.ParseDir(specsDir)
	fs.Custom = pkgs
	fs.ParseDiagnostics = append(fs.ParseDiagnostics, customDiags...)
	if m.APIKeys() != nil && !eff.Only(manifest.ControllerOpenCLI) {
		fs.Custom = append(fs.Custom, apiKeyHost())
	}
	if m.Backend.Auth != nil && m.Backend.Auth.OIDC != nil {
		fs.Custom = append(fs.Custom, oidcHost())
	}
	if eff.MFA {
		fs.Custom = append(fs.Custom, mfaHost())
	}

	if doc != nil {
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, misplacedTangdown(specsDir)...)
	}
	fs.Apps = map[string]*App{}
	if m.Extends != "" {
		fs.parseExtension(m, eff)
		fs.addServeHost(eff)
		return fs
	}
	names := manifest.AppDirs(specsDir)
	local := make(map[string]string)
	for _, name := range names {
		fs.readAppHosts(filepath.Join(specsDir, name), m.Backend.Module, local)
	}
	for _, name := range names {
		fs.Apps[name] = parseApp(fs, name, m, eff)
		fs.bindHosts(fs.Apps[name], nil, local)
	}
	fs.addServeHost(eff)
	ctx := tangine.NewContext()
	ctx.Set("controller", eff.Controller)
	ctx.Set("apps", len(fs.Apps))
	if v, _ := gate.CheckingMissingApp(ctx, nil); v > 0 {
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, diagnostic.Diagnostic{
			Pos: diagnostic.Pos{File: filepath.Join(specsDir, manifestFile)}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck,
			Code: opencli.CodeRead, Message: "backend.controller opencli needs an app with api/opencli.yaml",
		})
	}
	return fs
}
