//ff:func feature=cli type=command control=sequence
//ff:what checkFeatureCatalog — 카탈로그 하나를 읽어(readFeatures) 파싱되면 Check, app 폴더가 있으면 그 .yongol 잠금 대조까지
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkFeatureCatalog reads the catalog at path (readFeatures), runs
// Check when it parsed, and VerifyLock when its app folder holds a
// .yongol lock (checkFeatureDoc). A catalog in no app folder (no
// manifest.yaml above it) has no lock, and an app without a lock has
// approved nothing yet; neither is a problem of the catalog itself.
func checkFeatureCatalog(path string, isDir bool) []diagnostic.Diagnostic {
	doc, diags, app := readFeatures(path, isDir)
	return inspectSource(diags, func() []diagnostic.Diagnostic {
		if app == "" {
			return features.Check(doc)
		}
		doc.Mode = yongol.PathMode(manifest.Resolve(specsManifest(filepath.Dir(app))))
		return checkFeatureDoc(app, doc)
	})
}
