//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkTangdownSet — app 폴더의 services를 주어진 언어로 파싱해 파싱되면 Check, 파일 하나면 그 진단만
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkTangdownSet parses <app>/services in locale and runs Check when it
// parsed, keeping only the diagnostics of only when it is not "".
func checkTangdownSet(app, locale, only string) []diagnostic.Diagnostic {
	set, diags := tangdown.ParseDir(app, locale)
	cli := manifest.Resolve(specsManifest(filepath.Dir(app))).Only(manifest.ControllerOpenCLI)
	for _, d := range set.Docs {
		d.OpenCLI = cli
	}
	diags = inspectSource(diags, func() []diagnostic.Diagnostic { return tangdown.Check(set) })
	return onlyFile(diags, only)
}
