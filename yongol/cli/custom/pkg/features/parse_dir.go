//ff:func feature=features type=parser control=sequence
//ff:what ParseDir — app 폴더의 features 카탈로그를 읽는다(manifest features 경로, 없으면 features.yaml). 없으면 FTP-001과 안내
package features

import (
	"os"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseDir reads the features catalog of an app folder (<specs>/<app>);
// each app has its own catalog. path is the catalog relative to appDir as
// manifest.yaml declares it (features: a file or a folder, the same for
// every app); "" means the default FileName. A folder is never found by
// guessing: a project that splits its catalog names the folder in
// manifest.yaml.
func ParseDir(appDir, path string) (*Document, []diagnostic.Diagnostic) {
	advice := "if the catalog is split into a folder or kept elsewhere, name it in manifest.yaml (features: features/)"
	if path == "" {
		path = FileName
	} else {
		advice = "fix the features path in manifest.yaml; it is relative to each app folder"
	}
	full := filepath.Join(appDir, path)
	if _, err := os.Stat(full); err != nil {
		return nil, []diagnostic.Diagnostic{readDiag(full, err.Error(), advice)}
	}
	return ParsePath(full)
}
