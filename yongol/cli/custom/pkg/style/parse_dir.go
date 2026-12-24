//ff:func feature=style type=parser control=sequence
//ff:what ParseDir — 앱 폴더의 style.css를 Set으로 읽는다
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ParseDir reads the sheet of the app in appDir (layout.Shared, default
// <appDir>/style.css). A missing sheet is CSP-001. A style.css nothing
// reads (CSP-010) and a legacy DESIGN.md (CSL-001) in frontend/ or a
// layout.Frontends directory are reported. Diagnostics are sorted.
func ParseDir(appDir string, layout Layout) (*Set, []diagnostic.Diagnostic) {
	set := &Set{Dir: appDir}
	var diags []diagnostic.Diagnostic
	set.Shared, diags = readSheet(layout.sharedPath(appDir), "create the app's style.css here: every app folder has its own sheet")
	diags = append(diags, strays(appDir, layout)...)
	diagnostic.Sort(diags)
	return set, diags
}
