//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkAll — ParseAll 결과에 manifest 단독 검사, app마다 단독 검사(그 app 범위가 깨끗한 SSOT만), 그다음 교차 검사(app 안 짝 간선, app끼리 operationId, 공용 mo-pg)를 더한 진단
package cli

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkAll is every diagnostic of `yongl check`: the parse diagnostics of
// yongol.ParseAll, the manifest check, then for every app folder in name
// order the single-SSOT checks each package offers (checkApp), run for an
// SSOT only when its own parse gave no check-level diagnostic in that
// app's scope (appScope: the app's own documents and the shared ones), as
// `yongl <SSOT> check` does. OpenAPI, DDL, Models, Hurl and the user code
// check while parsing. Cross checks go after these (checkCross), each
// gated on the parse and single-SSOT diagnostics only, so no cross check
// skips another.
func checkAll(fs *yongol.Fullstack, tw string) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	diags := append([]diagnostic.Diagnostic(nil), fs.ParseDiagnostics...)
	ctx.Set("manifest", fs.Manifest != nil)
	ctx.Set("blockedMF", !generableFor(diags, "MF"))
	actions["validateManifest"] = func() error {
		diags = append(diags, manifest.Check(fs.Manifest, manifest.Options{Dir: fs.SpecsDir}).Diagnostics...)
		return nil
	}
	var single []diagnostic.Diagnostic
	actions["snapshot"] = func() error { single = diags; return nil }
	apps := slices.Sorted(maps.Keys(fs.Apps))
	scans := make([]func() error, 0, len(apps))
	for _, name := range apps {
		scans = append(scans, func() error {
			diags = append(diags, checkApp(fs, name, appScope(single, fs.SpecsDir, name, apps), tw)...)
			return nil
		})
	}
	ctx.Set("apps", scans)
	actions["crossChecks"] = func() error { diags = append(diags, checkCross(fs, diags)...); return nil }
	if err := check.InspectProject(ctx, nil); err != nil {
		panic(err)
	}
	return diags
}
