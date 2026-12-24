//ff:func feature=cli type=util control=sequence
//ff:what asyncAPIApps — 명세 폴더에서 api/asyncapi.yaml이 있는 app 폴더(이름 순)
package cli

import (
	"path/filepath"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func asyncAPIApps(specs string) []string {
	return slices.DeleteFunc(manifest.AppDirs(specs), func(app string) bool {
		return !isFile(filepath.Join(specs, app), manifest.AppAsyncAPI)
	})
}
