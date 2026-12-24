//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkFeatures — features 카탈로그(파일, 폴더, app 폴더, 또는 specs 폴더면 app 폴더마다)를 파싱·단독 검사하고, app 폴더에 .yongol이 있으면 승인 잠금도 대조한다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkFeatures checks the catalog at path (checkFeatureCatalog); a specs
// directory (it holds manifest.yaml) has one catalog per app folder
// (manifest.AppDirs), checked in name order.
func checkFeatures(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if !isDir {
		return checkFeatureCatalog(path, false)
	}
	if ds, ok := checkExtension(path, yongol.KindFeatures, ""); ok {
		return ds
	}
	if !isFile(path, manifestFile) {
		return checkFeatureCatalog(path, isDir)
	}
	var diags []diagnostic.Diagnostic
	for _, app := range manifest.AppDirs(path) {
		diags = append(diags, checkFeatureCatalog(filepath.Join(path, app), true)...)
	}
	return diags
}
