//ff:func feature=manifest type=parser control=sequence
//ff:what ParseDir — specs 폴더의 manifest.yaml을 읽는다
package manifest

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseDir parses <specsDir>/manifest.yaml.
func ParseDir(specsDir string) (*Document, []diagnostic.Diagnostic) {
	return ParseFile(filepath.Join(specsDir, "manifest.yaml"))
}
