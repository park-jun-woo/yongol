//ff:func feature=generate type=generator control=sequence
//ff:what generateBackend — 공용 Go 모델과 TANGDOWN를 생성하고 선언한 계약의 진입점(Gin, Cobra, WebSocket)을 붙인다
package generate

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"golang.org/x/mod/module"
)

// generateBackend writes a Cobra executable per app with an OpenCLI document and a shared Gin backend for every app
// with an OpenAPI document (backendApps): go.mod; internal/api/<pkg> per
// app (oapi-codegen, package <pkg>: the app name without '-');
// internal/db (sqlc) and internal/model when the one database folder
// specs/dbs/<name> has a sqlc.yaml (several databases are an error, see
// Check); internal/convert; internal/tangdown/<pkg>/services/<dir> per app
// (tangdown gen, one Go package per TANGDOWN package of <app>/services);
// internal/service (one Server; one bridge per operation of every app and
// one handler per features topic of every app; an operation or handler
// whose flow calls a writing query runs in a transaction unless its
// app's features entry says transaction: false); internal/middleware; and
// cmd/main.go (one route group per app: route_prefix, the host check of
// its domains, the roles check of its roles; the in-memory queue and its
// subscriptions when any app's features publishes or subscribes). An app
// with an AsyncAPI server document adds internal/async and a WebSocket
// listener, and one with the contract of a WebSocket client the same package
// without a connection (generateClients). Beside commands or with that listener the servers are the
// package internal/serve, which a command or cmd/main.go runs
// (generateEntries). go.mod
// lists tangine and, when generated code imports it, tangdown, plus replace
// lines to the local checkouts yongl was built from (replacesFor); `go
// mod tidy` is left to the caller (yongl gen runs it).
func generateBackend(fs *yongol.Fullstack, backend string) error {
	m := fs.Manifest.Manifest
	eff := manifest.Resolve(m)
	if err := module.CheckImportPath(m.Backend.Module); err != nil {
		return fmt.Errorf("backend.module: %w", err)
	}
	module := m.Backend.Module
	if err := copyAppHosts(fs, backend); err != nil {
		return err
	}
	api := eff.Has(manifest.ControllerOpenAPI)
	if err := refuseMFA(fs, eff); err != nil {
		return err
	}
	apps, err := backendApps(fs, eff)
	if err != nil {
		return err
	}
	ws, dials := len(wsApps(apps)) > 0, len(clientApps(apps)) > 0
	mod := func(tangdown bool) error {
		replaces := replacesFor(tangdown)
		// A standard host can also be explicitly referenced by its full module path.
		for _, r := range replaces {
			if dir := fs.HostModules[r.Path]; dir != "" && filepath.Clean(dir) != filepath.Clean(r.Dir) && strconv.Quote(dir) != r.Dir {
				return fmt.Errorf("host module conflicts with generator dependency %s", r.Path)
			}
		}
		replaces = slices.DeleteFunc(replaces, func(r replaceData) bool { return fs.HostModules[r.Path] != "" })
		for _, name := range slices.Sorted(maps.Keys(fs.HostModules)) {
			replaces = append(replaces, replaceData{name, strconv.Quote(fs.HostModules[name])})
		}
		if err := renderTemplate("go.mod.tmpl", filepath.Join(backend, "go.mod"), goModData{Module: module, Tangdown: tangdown, Replaces: replaces, CLI: eff.Has(manifest.ControllerOpenCLI), HTTP: api, WS: ws, Client: dials, OIDC: hasOIDC(m)}); err != nil {
			return err
		}
		return mergeCustomModules(fs, backend)
	}
	for _, name := range []string{"oplog.go", "logtransport.go"} {
		if err := renderTemplate(name+".tmpl", filepath.Join(backend, "internal", "oplog", name), m.Metadata); err != nil {
			return err
		}
	}
	if err := mod(false); err != nil {
		return err
	}
	if api {
		if err := generateAPIs(apps, backend); err != nil {
			return err
		}
	}
	dbDir, err := databaseDir(fs)
	if err != nil {
		return err
	}
	db, err := generateDB(dbDir, backend, module, ws)
	if err != nil {
		return err
	}
	if api || db || ws || dials {
		if err := renderTemplate("convert.go.tmpl", filepath.Join(backend, "internal", "convert", "convert.go"), nil); err != nil {
			return err
		}
	}
	if err := generateMFA(backend, module, m, eff, db); err != nil {
		return err
	}
	needsTangdown, err := generateAppFlows(apps, fs.SpecsDir, backend, module, db, writeQueries(fs.Databases))
	if err != nil {
		return err
	}
	if err := generateClients(backend, module, clientApps(apps), api); err != nil {
		return err
	}
	if err := generateEntries(backend, module, m, eff, apps, db); err != nil {
		return err
	}
	if err := mod(needsTangdown); err != nil {
		return err
	}
	if api {
		return generateAuthz(filepath.Dir(backend), m.Metadata.Name, httpApps(apps))
	}
	return nil
}
