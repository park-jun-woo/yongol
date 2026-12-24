//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkTangdown — app 폴더의 services(또는 specs 폴더면 services가 있는 app 폴더마다)를 specs manifest의 backend.tangdown 언어로 파싱해(기본값 없음: manifest가 없으면 MFP-001, 키가 없으면 MFV-060로 멈춘다) 파싱되면 Check한다. 파일이면 services 전체를 읽고 그 파일 진단만 남긴다. services 밖이면 YGP-002
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkTangdown reads <app>/services with tangdown.ParseDir, in the language
// backend.tangdown of the specs manifest.yaml (tangdownLocale, read in the
// parent of the app folder; without it only the manifest diagnostic
// MFP-001 or MFV-060, nothing parsed), and runs Check when it parsed. A
// specs directory (it holds manifest.yaml) checks every app folder that
// has services/, in name order. Otherwise tangdownSpecs finds the app folder;
// for one file only its diagnostics are kept (rules look across
// documents). A path that fits no services layout is its YGP-002
// diagnostic.
func checkTangdown(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	clean := filepath.Clean(path)
	if !isDir || !isFile(clean, manifestFile) {
		app, only, diags := tangdownSpecs(path, isDir)
		if diags != nil {
			return diags
		}
		return checkTangdownApp(app, only)
	}
	locale, diags := tangdownLocale(clean)
	if locale == "" {
		return diags
	}
	if ds, ok := checkExtension(clean, yongol.KindTANGDOWN, ""); ok {
		return ds
	}
	for _, app := range manifest.AppDirs(clean) {
		if dir := filepath.Join(clean, app); hasServices(dir) == nil {
			diags = append(diags, checkTangdownSet(dir, locale, "")...)
		}
	}
	return diags
}
