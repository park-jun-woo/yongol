//ff:func feature=generate type=util control=selection
//ff:what seeImportPath — 참조 논리 경로의 백엔드 Go import 경로(app services 안 TANGDOWN 패키지 디렉터리 → 그 app의 생성 패키지, yongol/model → internal/model, yongol/serve → internal/serve, yongol/async → internal/async/<app>, tangstd/·tangdown/ → 그 모듈, 그 밖 → backend.module 아래)
package generate

import (
	"path"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// seeImportPath resolves the logical See path pkg of a document in
// <app>/services/<dir> to a Go import path of the generated backend; app
// is the app's Go package name (appPkg). A path relative to dir that is a
// directory of TANGDOWN documents (groups, the app's own services) is a
// TANGDOWN package — it wins over a Go package of the same path, as in tangdown's
// registry — and becomes its generated package under
// internal/tangdown/<app>; yongol/model is the
// generated model package, yongol/serve the generated servers a command
// runs and yongol/async the send operations of the app's own AsyncAPI
// document. The built-in prefixes map to their modules
// (tangstd/<pkg> → resolved by TANGDOWN, tangdown/<pkg> →
// github.com/tangine/tangcore/go/pkg/<pkg>), domain-qualified imports are absolute. Other paths are relative
// to the project root, the backend module (manifest backend.module):
// internal/<path> is user code copied to the backend's internal/. A
// relative TANGDOWN package path (".", "..", "./…", "../…") that names no
// TANGDOWN package resolves to nothing (false).
func seeImportPath(pkg, dir, module, app string, groups map[string][]*tangdown.Document) (string, bool) {
	const tangdownPrefix, stdPrefix = "tangdown/", "tangstd/"
	domain, _, _ := strings.Cut(pkg, "/")
	switch {
	case strings.Contains(domain, ".") && !strings.HasPrefix(domain, "."):
		return pkg, true
	case groups[path.Join(dir, pkg)] != nil:
		return flowImport(module, app, path.Join(dir, pkg)), true
	case pkg == "yongol/model":
		return module + "/internal/model", true
	case pkg == tangdown.PathServe:
		return module + "/internal/serve", true
	case pkg == tangdown.PathAsync:
		return module + "/internal/async/" + app, true
	case pkg == tangdown.PathAPIKey:
		return module + "/internal/apikey", true
	case pkg == tangdown.PathOIDC:
		return module + "/internal/oidc", true
	case pkg == tangdown.PathMFA:
		return module + "/internal/mfa", true
	case strings.HasPrefix(pkg, stdPrefix):
		return "", false // TANGDOWN resolves logical standard packages for the target language.
	case strings.HasPrefix(pkg, tangdownPrefix):
		return "github.com/tangine/tangcore/go/pkg/" + strings.TrimPrefix(pkg, tangdownPrefix), true
	case pkg == ".", pkg == "..", strings.HasPrefix(pkg, "./"), strings.HasPrefix(pkg, "../"):
		return "", false
	}
	return module + "/" + pkg, true
}
