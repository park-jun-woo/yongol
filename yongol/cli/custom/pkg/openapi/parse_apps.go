//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what ParseApps — app마다 <specs>/<app>/api/openapi.yaml을 파싱한다(파일이 없으면 그 app은 비움)
package openapi

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseApps parses each app's OpenAPI file, <specsDir>/<app>/api/openapi.yaml
// (manifest.AppOpenAPI), in app-name order. An app whose file does not
// exist gets no entry and no diagnostic: the OpenAPI SSOT is absent
// there, and presence is the caller's to record.
func ParseApps(specsDir string, apps []string) (map[string]*Document, []diagnostic.Diagnostic) {
	out := map[string]*Document{}
	var diags []diagnostic.Diagnostic
	for _, app := range slices.Sorted(slices.Values(apps)) {
		path := filepath.Join(specsDir, app, filepath.FromSlash(manifest.AppOpenAPI))
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		doc, ds := ParseFile(path)
		out[app] = doc
		diags = append(diags, ds...)
	}
	return out, diags
}
