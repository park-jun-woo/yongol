//ff:func feature=manifest type=util control=sequence
//ff:what featuresPathProblem — features 경로가 app 폴더 안의 .yaml 파일(manifest.yaml 아님)이나 하위 폴더가 아닌 까닭(없으면 "")
package manifest

import (
	"path"
	"strings"
)

// featuresPathProblem says why p does not name a features catalog inside
// an app folder (each app reads its own, specs/<app>/<p>), or "" when it
// does. One trailing "/" marks a folder; a name with an extension must be
// a .yaml file (lower case: .yml and .YAML are refused, as the features
// reader refuses them), one without is a folder. The app folder itself is
// refused: it holds the app's other documents, not only the catalog. So
// is manifest.yaml as the catalog file (the reserved name).
func featuresPathProblem(p string) string {
	dir := strings.TrimSuffix(p, "/")
	if dir == "" || dir == "." {
		return "names the app folder itself, which holds the app's other documents; give a .yaml file or a folder inside it"
	}
	if why := specsPathProblem(dir); why != "" {
		return why
	}
	if dir == p && path.Base(dir) == "manifest.yaml" {
		return "names manifest.yaml, which is reserved for the manifest; give the features catalog file"
	}
	if ext := path.Ext(dir); dir == p && ext != "" && ext != ".yaml" {
		return "must name a .yaml file, or a folder"
	}
	return ""
}
