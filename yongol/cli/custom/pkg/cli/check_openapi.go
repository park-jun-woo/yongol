//ff:func feature=cli type=command control=sequence
//ff:what checkOpenAPI — OpenAPI 파일 하나, app 폴더 하나, 또는 specs 폴더의 app 폴더마다 api/openapi.yaml을 파싱하고 app끼리 operationId 중복(OAV-008)을 본다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkOpenAPI parses one OpenAPI file, or the api/openapi.yaml of every
// app folder of a specs directory (it holds manifest.yaml;
// openapi.ParseApps with manifest.AppDirs) and, when they all parsed,
// compares their operationIds (openapi.CheckApps, OAV-008). Any other
// directory is one app folder: its parent is the specs directory.
// OpenAPI has no other rule table: kin-openapi's own validation is part
// of the parse.
func checkOpenAPI(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if !isDir {
		_, diags := openapi.ParseFile(path)
		return diags
	}
	clean := filepath.Clean(path)
	specs, apps := filepath.Dir(clean), []string{filepath.Base(clean)}
	if isFile(clean, manifestFile) {
		specs, apps = clean, manifest.AppDirs(clean)
	}
	docs, diags := openapi.ParseApps(specs, apps)
	return inspectSource(diags, func() []diagnostic.Diagnostic {
		return openapi.CheckApps(docs)
	})
}
