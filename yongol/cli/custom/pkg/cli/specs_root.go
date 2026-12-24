//ff:func feature=cli type=util control=iteration dimension=1
//ff:what specsRoot — 경로 위로 올라가며 manifest.yaml이 있는 가장 가까운 폴더(specs)를 찾는다. 없으면 ""(specs 폴더가 없다)
package cli

import (
	"os"
	"path/filepath"
)

// specsRoot returns the specs directory of a features file or folder: the
// nearest directory above path that holds manifest.yaml, the only mark of
// a specs directory. It is "" when there is none: the catalog is checked
// on its own, with no lock to compare.
func specsRoot(path string) string {
	for dir := filepath.Dir(filepath.Clean(path)); ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, manifestFile)); err == nil {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}
