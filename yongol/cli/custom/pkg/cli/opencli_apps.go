//ff:func feature=cli type=util control=sequence
//ff:what openCLIApps — specs 폴더에서 OpenCLI 계약을 읽을 app 폴더. 복합이면 api/opencli.yaml이 있는 app만
package cli

import (
	"path/filepath"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// openCLIApps lists the app folders of specs whose OpenCLI contract is
// checked: every app, or, when manifest.yaml declares several contracts,
// the apps holding the file (MFV-077 says when one is missing).
func openCLIApps(specs string) []string {
	apps := manifest.AppDirs(specs)
	if !manifest.Resolve(specsManifest(specs)).Mixed() {
		return apps
	}
	return slices.DeleteFunc(apps, func(app string) bool {
		return !isFile(filepath.Join(specs, app), manifest.AppOpenCLI)
	})
}
