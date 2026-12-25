//ff:func feature=cli type=command control=sequence
//ff:what checkAppCross — app 하나 안의 짝 교차 검사(cs-st, st-oa, st-mf, hu-oa, ft-oa, ft-oc, oc-tg, ft-aa, aa-tg, aa-mf, ft-pg, oa-tg, oa-mf, oa-pg, tg-mo, tg-pg, tg-mf, TANGDOWN op·Funcs). 간선마다 양쪽이 있고 그 app 범위에 양쪽의 check 수준 진단이 없을 때만
package cli

import (
	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/cs-st"
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/ft-oa"
	"github.com/park-jun-woo/yongol/pkg/ft-pg"
	"github.com/park-jun-woo/yongol/pkg/hu-oa"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/oa-pg"
	"github.com/park-jun-woo/yongol/pkg/oa-tg"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/st-mf"
	"github.com/park-jun-woo/yongol/pkg/st-oa"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/tg-mf"
	"github.com/park-jun-woo/yongol/pkg/tg-mo"
	"github.com/park-jun-woo/yongol/pkg/tg-pg"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkAppCross runs every pair edge (pkg/README.md) between the
// documents of the app folder name, and between them and the shared
// databases (tables, queries) and user code: an edge runs when both of
// its SSOTs were read and scope (appScope) holds no check-level
// diagnostic of either (generableFor; DDL is PG, Models MO, TANGDOWN TG and
// YG, user code TS), which is what each package Check assumes. The
// packages get this app's documents only, keyed by the app name. With the
// frontend off there is no STML site and no Style, so cs-st and st-oa do
// not run. oa-tg groups the TANGDOWN documents by operationId, which the
// TANGDOWN profile rule YGV-013 guarantees once TANGDOWN is clean. oa-pg
// compares the components.schemas named after a table with its columns,
// ft-pg the features tables with the DDL tables, and st-mf the STML site
// (with this app's OpenAPI security) with the shared manifest auth and
// roles, and tg-mf the TANGDOWN claim reads, role literals and token
// claims with the shared manifest auth and roles.
// oa-tg also gets the STML site when neither it nor st-oa has a check-level
// diagnostic: a page may read the query of its GET operation (OATGL-001).
// oa-mf compares the API key schemes of the OpenAPI operations with
// backend.auth.api_key.
// tg-mo also
// reads the DDL tables, this app's OpenAPI and the manifest claims that
// are clean (tgmoSources) to trace argument value kinds (TGMOV-010).
// The TANGDOWN operation documents are compared with the app's features ops
// (YGV-033) and the TANGDOWN calls into specs/internal with their Funcs
// registries (YGV-034).
// In a project with several contracts the features catalog is compared
// with the OpenAPI, the OpenCLI and the AsyncAPI contract even when the app lacks that
// file: an op whose path is for the missing one is then reported. So it is
// in an app that is a WebSocket client.
func checkAppCross(fs *yongol.Fullstack, name string, scope []diagnostic.Diagnostic, tables map[string][]schema.Table, queries map[string][]schema.Query) []diagnostic.Diagnostic {
	app := fs.Apps[name]
	catalogs := catalogOps(app)
	var sites map[string]*stml.Site
	if app.Frontend != nil {
		sites = map[string]*stml.Site{name: app.Frontend}
	}
	var apis map[string]*openapi.Document
	if app.OpenAPI != nil {
		apis = map[string]*openapi.Document{name: app.OpenAPI}
	}
	var out []diagnostic.Diagnostic
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	count := 0
	if app.Services != nil {
		count = len(app.Services.Docs)
	}
	ctx.Set("features", app.Features != nil)
	ctx.Set("serviceDocuments", app.Services != nil)
	ctx.Set("style", app.Style != nil)
	ctx.Set("site", app.Frontend != nil)
	ctx.Set("serviceCount", count)
	ctx.Set("hurls", len(app.HurlFiles))
	ctx.Set("api", apis != nil)
	ctx.Set("cli", app.OpenCLI != nil)
	ctx.Set("mixed", app.Features != nil && app.Features.Mode == features.ModeMixed)
	ctx.Set("blockedOC", !generableFor(scope, "OC"))
	actions["cli-services"] = func() error {
		out = append(out, opencli.CheckServices(app.OpenCLI, app.Services, catalogs)...)
		return nil
	}
	actions["cli-features"] = func() error {
		out = append(out, opencli.CheckFeatures(app.OpenCLI, app.Features)...)
		return nil
	}
	messages := app.AsyncAPI
	ctx.Set("async", messages.HasMessages())
	ctx.Set("blockedAA", !generableFor(scope, "AA"))
	actions["async-services"] = func() error {
		out = append(out, asyncapi.CheckServices(messages, app.Services, catalogs)...)
		return nil
	}
	actions["async-features"] = func() error {
		out = append(out, asyncapi.CheckFeatures(messages, app.Features)...)
		return nil
	}
	actions["async-auth"] = func() error {
		out = append(out, asyncapi.CheckManifest(messages, fs.Manifest.Manifest)...)
		return nil
	}
	ctx.Set("tables", tables != nil)
	ctx.Set("queries", queries != nil)
	ctx.Set("manifest", fs.Manifest != nil)
	ctx.Set("auth", fs.Manifest != nil && fs.Manifest.Manifest != nil)
	ctx.Set("blockedCS", !generableFor(scope, "CS"))
	ctx.Set("blockedFT", !generableFor(scope, "FT"))
	ctx.Set("blockedHU", !generableFor(scope, "HU"))
	ctx.Set("blockedMF", !generableFor(scope, "MF"))
	ctx.Set("blockedMO", !generableFor(scope, "MO"))
	ctx.Set("blockedOA", !generableFor(scope, "OA"))
	ctx.Set("blockedPG", !generableFor(scope, "PG"))
	ctx.Set("blockedST", !generableFor(scope, "ST"))
	ctx.Set("blockedTG", !generableFor(scope, "TG"))
	ctx.Set("blockedTS", !generableFor(scope, "TS"))
	ctx.Set("blockedYG", !generableFor(scope, "YG"))
	actions["style-site"] = func() error {
		out = append(out, csst.Check(app.Style, sites)...)
		return nil
	}
	var querySite *stml.Site
	actions["site-api"] = func() error {
		ds := stoa.Check(sites, apis)
		out = append(out, ds...)
		if diagnostic.Generable(ds) {
			querySite = app.Frontend
		}
		return nil
	}
	actions["hurl-api"] = func() error {
		out = append(out, huoa.Check(app.HurlFiles, apis, declaredManifest(fs).APIKeys() != nil)...)
		return nil
	}
	actions["features-api"] = func() error {
		out = append(out, ftoa.Check(app.Features, apis)...)
		return nil
	}
	actions["features-schema"] = func() error {
		out = append(out, ftpg.Check(app.Features, tables)...)
		return nil
	}
	actions["site-auth"] = func() error {
		out = append(out, stmf.Check(sites, apis, fs.Manifest)...)
		return nil
	}
	actions["api-services"] = func() error {
		out = append(out, oatg.Check(app.Services, apis, catalogs, querySite)...)
		return nil
	}
	actions["api-auth"] = func() error {
		out = append(out, openapi.CheckManifest(app.OpenAPI, fs.Manifest.Manifest)...)
		return nil
	}
	actions["api-schema"] = func() error {
		out = append(out, oapg.Check(apis, tables)...)
		return nil
	}
	actions["services-models"] = func() error {
		dt, da, dc := tgmoSources(fs, scope, tables, apis)
		out = append(out, tgmo.Check(app.Services, queries, dt, da, dc)...)
		return nil
	}
	actions["services-schema"] = func() error {
		out = append(out, tgpg.Check(app.Services, tables)...)
		return nil
	}
	actions["services-auth"] = func() error {
		out = append(out, tgmf.Check(app.Services, fs.Manifest.Manifest, keyOps(app, fs.Manifest.Manifest))...)
		return nil
	}
	actions["service-operations"] = func() error {
		out = append(out, tangdown.CheckOps(app.Services, app.Features)...)
		return nil
	}
	actions["service-hosts"] = func() error {
		out = append(out, tangdown.CheckFuncs(app.Services, app.Hosts(fs.Custom), unreadHosts(scope)...)...)
		return nil
	}
	if err := check.InspectPairs(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
