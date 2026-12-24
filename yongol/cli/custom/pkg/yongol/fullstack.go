//ff:type feature=orchestrator type=model
//ff:what 모든 SSOT 파싱 결과를 담는 풀스택 컨테이너(공용 SSOT + app별 SSOT)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Fullstack holds the parse result of every SSOT, one field per SSOT.
// It holds parse results only: values derived from them are computed
// elsewhere and are not stored here.
type Fullstack struct {
	HostModules map[string]string // local framework and consumer module paths → absolute folders
	SpecsDir    string            // root directory the SSOTs were parsed from

	Manifest *manifest.Document // parsed decisions + source positions; defaults applied via manifest.Resolve

	// Apps holds the SSOTs of every app folder specs/<app>/ (the folder
	// is the app, even when there is only one), keyed by app name.
	Apps map[string]*App

	// Databases holds the DDL tables and sqlc queries of every database,
	// keyed by its name: the name of its folder specs/dbs/<name>/. Empty
	// when specs/dbs is absent. yongl gen generates one database for now
	// (PGV-006). Shared by every app.
	Databases map[string]*Database

	// Custom holds the registries of shared internal/ code, app custom/pkg/
	// packages (consumer/pkg/...) and referenced external Go hosts.
	Custom []custom.Package

	// Presences holds the presence state of the shared SSOT kinds
	// (Manifest, DDL, Models). The app kinds are in App.Presences.
	Presences        map[SSOTKind]SSOTPresence
	ParseDiagnostics []diagnostic.Diagnostic // every error collected during parsing
}
