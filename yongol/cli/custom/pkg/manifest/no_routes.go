//ff:func feature=manifest type=util control=sequence
//ff:what noRoutes — 복합 프로젝트에서 OpenAPI 계약이 없어 HTTP 라우트가 없는 app인지(specs 폴더를 알 때만)
package manifest

import (
	"path/filepath"
	"slices"
)

// noRoutes reports whether app serves no HTTP route: the project declares
// several contracts and the app's folder holds no OpenAPI document.
func noRoutes(in *input, app string) bool {
	return in.e.Mixed() && in.dir != "" && !slices.Contains(appContracts(filepath.Join(in.dir, app), in.e), ControllerOpenAPI)
}
