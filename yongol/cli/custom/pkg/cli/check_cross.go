//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkCross — 교차 검사: app마다 그 app 안 짝 간선(checkAppCross), app끼리 OpenCLI binary·operationId 중복(OAV-008)·WebSocket 경로 중복(AAV-014), 서버를 띄우는 명령(OCTGV-002), 공용 DB의 mo-pg, 공용 DB ↔ manifest(pg-mf), 모든 app features ↔ 공용 manifest(ft-mf)
package cli

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/ft-mf"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/mo-pg"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/pg-mf"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkCross runs the cross checks on the parse results of fs. single
// holds the parse and single-SSOT diagnostics only. Every pair edge that
// involves an app's documents runs inside one app (checkAppCross, gated
// on that app's scope): one app's documents are never compared with
// another app's, only with the shared SSOTs. Across apps only the
// operationIds are compared (openapi.CheckApps, OAV-008: every operation
// is one handler of the one backend), when no OpenAPI document has a
// check-level diagnostic, and the paths of the AsyncAPI servers (asyncapi.CheckApps,
// AAV-014); and with commands beside an HTTP or WebSocket server a command of
// some app starts the servers (opencli.CheckServer, OCTGV-002). mo-pg compares the shared databases once,
// pg-mf the shared databases with the shared manifest auth, and
// ft-mf the shared manifest with the features of every app at once (the
// one backend serves them all, so a manifest op key must be an op of
// some app). With two-factor login on, checkMFA reads every app at once. The cross checks do not gate one another.
func checkCross(fs *yongol.Fullstack, single []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	tables, queries := databaseTables(fs), databaseQueries(fs)
	apps := slices.Sorted(maps.Keys(fs.Apps))
	var out []diagnostic.Diagnostic
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	scans := make([]func() error, 0, len(apps))
	var clis []*opencli.Document
	var services []*tangdown.Set // of the app of each of clis
	for _, name := range apps {
		if cli := fs.Apps[name].OpenCLI; cli != nil {
			clis = append(clis, cli)
			services = append(services, fs.Apps[name].Services)
		}
		scans = append(scans, func() error {
			out = append(out, checkAppCross(fs, name, appScope(single, fs.SpecsDir, name, apps), tables, queries)...)
			return nil
		})
	}
	ctx.Set("apps", scans)
	ctx.Set("cliCount", len(clis))
	actions["cli-binaries"] = func() error { out = append(out, opencli.CheckApps(clis)...); return nil }
	ctx.Set("serviceDocuments", !slices.Contains(services, nil))
	actions["cli-server"] = func() error { out = append(out, opencli.CheckServer(clis, services)...); return nil }
	messages := appMessages(fs)
	ctx.Set("asyncCount", len(messages))
	ctx.Set("blockedAA", !generableFor(single, "AA"))
	actions["async-routes"] = func() error {
		out = append(out, asyncapi.CheckApps(messages, routePrefixes(fs))...)
		return nil
	}
	apis := appAPIs(fs)
	ctx.Set("serverCount", len(apis)+len(messages))
	fts := appFeatures(fs)
	ctx.Set("apiCount", len(apis))
	ctx.Set("tables", tables != nil)
	ctx.Set("queries", queries != nil)
	ctx.Set("apiKeys", declaredManifest(fs).APIKeys() != nil)
	ctx.Set("manifest", fs.Manifest != nil)
	ctx.Set("features", fts != nil)
	ctx.Set("blockedFT", !generableFor(single, "FT"))
	ctx.Set("blockedMF", !generableFor(single, "MF"))
	ctx.Set("blockedMO", !generableFor(single, "MO"))
	ctx.Set("blockedOA", !generableFor(single, "OA"))
	ctx.Set("blockedOC", !generableFor(single, "OC"))
	ctx.Set("blockedTG", !generableFor(single, "TG"))
	ctx.Set("blockedYG", !generableFor(single, "YG"))
	ctx.Set("blockedPG", !generableFor(single, "PG"))
	actions["across-apps"] = func() error {
		out = append(out, openapi.CheckApps(apis)...)
		return nil
	}
	actions["models-schema"] = func() error {
		out = append(out, mopg.Check(tables, queries)...)
		return nil
	}
	actions["schema-auth"] = func() error {
		out = append(out, pgmf.Check(fs.Manifest, tables, sqlcDatabases(fs))...)
		return nil
	}
	actions["feature-auth"] = func() error {
		out = append(out, ftmf.Check(fts, fs.Manifest)...)
		return nil
	}
	if err := check.InspectShared(ctx, nil); err != nil {
		panic(err)
	}
	return append(out, checkMFA(fs, single)...)
}
