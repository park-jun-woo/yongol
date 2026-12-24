//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkExtension — 상속된 앱은 전체 검사와 같은 합성 결과에서 요청한 명세만 검사한다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// An extension composes one app. Keep manifest errors even for a single
// service file, since an invalid mount prevents the package check itself.
func checkExtension(path string, kind yongol.SSOTKind, only string) ([]diagnostic.Diagnostic, bool) {
	root := filepath.Clean(path)
	if !isFile(root, manifestFile) {
		root = filepath.Dir(root)
	}
	if !isFile(root, manifestFile) || specsManifest(root).Extends == "" {
		return nil, false
	}
	fs := yongol.ParseAll(root)
	if root != filepath.Clean(path) && len(fs.Apps) > 0 && fs.Apps[filepath.Base(path)] == nil {
		return nil, false
	}
	prefixes := map[yongol.SSOTKind][]string{
		yongol.KindTANGDOWN:    {"TG", "YG"},
		yongol.KindFeatures: {"FT"},
		yongol.KindOpenCLI:  {"OC"},
	}[kind]
	var mount, source []diagnostic.Diagnostic
	for _, d := range fs.ParseDiagnostics {
		switch {
		case codePrefix(d.Code) == "MF":
			mount = append(mount, d)
		case hasAnyPrefix(d.Code, prefixes):
			source = append(source, d)
		}
	}
	if !diagnostic.Generable(mount) {
		return mount, true
	}
	ds := inspectSource(source, func() []diagnostic.Diagnostic {
		for name, app := range fs.Apps {
			switch {
			case kind == yongol.KindFeatures && app.Features != nil:
				return checkFeatureDoc(filepath.Join(root, name), app.Features)
			case kind == yongol.KindTANGDOWN && app.Services != nil:
				return tangdown.Check(app.Services)
			case kind == yongol.KindOpenCLI && app.OpenCLI != nil:
				return opencli.CheckApps([]*opencli.Document{app.OpenCLI})
			}
		}
		return nil
	})
	return append(mount, onlyFile(ds, only)...), true
}
