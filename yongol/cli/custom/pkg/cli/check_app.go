//ff:func feature=cli type=command control=sequence
//ff:what checkApp — app 하나의 단독 검사(features·잠금, TANGDOWN, Style·Build, STML). 그 app 범위(appScope)에 그 SSOT의 check 수준 진단이 없을 때만
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/stml"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkApp runs the single-SSOT checks of the app folder name: the
// features catalog (with its .yongol lock in the app folder), TANGDOWN,
// Style (Check and Build with the Tailwind CLI tw) and STML, each only
// when it was read and scope (the prior diagnostics of this app and the
// shared SSOTs, appScope) holds no check-level diagnostic of it.
func checkApp(fs *yongol.Fullstack, name string, scope []diagnostic.Diagnostic, tw string) []diagnostic.Diagnostic {
	app := fs.Apps[name]
	var out []diagnostic.Diagnostic
	ctx := tangine.NewContext()
	actions := map[string]any{}
	ctx.Set("actions", actions)
	ctx.Set("features", app.Features != nil)
	ctx.Set("serviceDocuments", app.Services != nil)
	ctx.Set("style", app.Style != nil)
	ctx.Set("site", app.Frontend != nil)
	ctx.Set("blockedCS", !generableFor(scope, "CS"))
	ctx.Set("blockedFT", !generableFor(scope, "FT"))
	ctx.Set("blockedST", !generableFor(scope, "ST"))
	ctx.Set("blockedTG", !generableFor(scope, "TG"))
	ctx.Set("blockedYG", !generableFor(scope, "YG"))
	actions["features"] = func() error {
		out = append(out, checkFeatureDoc(filepath.Join(fs.SpecsDir, name), app.Features)...)
		return nil
	}
	actions["services"] = func() error {
		out = append(out, tangdown.Check(app.Services)...)
		return nil
	}
	actions["style"] = func() error {
		out = append(out, style.Check(app.Style)...)
		return nil
	}
	actions["buildStyle"] = func() error {
		out = append(out, style.Build(app.Style, style.Tailwind{CLI: tw})...)
		return nil
	}
	actions["frontend"] = func() error {
		out = append(out, stml.Check(app.Frontend)...)
		return nil
	}
	if err := check.InspectApp(ctx, nil); err != nil {
		panic(err)
	}
	return out
}
