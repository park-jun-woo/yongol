//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkStyle — style.css 시트(파일, app 폴더, 또는 specs 폴더면 app 폴더마다)를 파싱해 파싱되면 Check와 Build(Tailwind CLI 없으면 CSL-007)를 돌린다. specs의 frontend.enabled: false면 아무것도 하지 않는다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkStyle checks one sheet file, or the style.css of every app folder
// of a specs directory (it holds manifest.yaml; manifest.AppDirs, name
// order), or of one app folder (its parent is the specs directory), with
// checkStyleSet. A specs directory with frontend.enabled: false has no
// sheets: its style is ignored, so nothing is checked or built.
func checkStyle(path string, isDir bool, opt checkOptions) []diagnostic.Diagnostic {
	if !isDir {
		return checkStyleSet(path, false, opt)
	}
	clean := filepath.Clean(path)
	specs, apps := filepath.Dir(clean), []string{filepath.Base(clean)}
	if isFile(clean, manifestFile) {
		specs, apps = clean, manifest.AppDirs(clean)
	}
	eff := manifest.Resolve(specsManifest(specs))
	if !eff.Frontend {
		return nil
	}
	var diags []diagnostic.Diagnostic
	for _, app := range apps {
		if eff.Mixed() && !isFile(filepath.Join(specs, app), manifest.AppOpenAPI) {
			continue
		}
		diags = append(diags, checkStyleSet(filepath.Join(specs, app), true, opt)...)
	}
	return diags
}
