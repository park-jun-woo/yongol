//ff:func feature=cli type=command control=sequence
//ff:what checkManifest — manifest.yaml(또는 specs 폴더의 것)을 파싱하고 파싱되면 그 폴더의 브랜드 이미지까지 Check(면제 없음)한다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkManifest parses manifest.yaml (path, or <path>/manifest.yaml) and
// runs Check with no lint waived when it parsed, reading the brand images
// from the folder of manifest.yaml (Options.Dir). A rule graph that cannot
// be built is a diagnostic of Check too (MFV-056).
func checkManifest(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	parse := manifest.ParseFile
	if isDir {
		parse = manifest.ParseDir
	}
	doc, diags := parse(path)
	return inspectSource(diags, func() []diagnostic.Diagnostic {
		dir := path
		if !isDir {
			dir = filepath.Dir(path)
		}
		return manifest.Check(doc, manifest.Options{Dir: dir}).Diagnostics
	})
}
