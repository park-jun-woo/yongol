//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what appContracts — app 폴더가 가진 계약 가운데 선언된 종류를 정해진 순서로
package manifest

import (
	"os"
	"path/filepath"
)

// appContracts lists the contract kinds e declares whose file the app
// folder appDir holds, in table order. Whether the file parses is not
// asked: its own check says so.
func appContracts(appDir string, e *Effective) []string {
	var out []string
	for _, c := range contracts {
		if !e.Has(c.Kind) {
			continue
		}
		if _, err := os.Stat(filepath.Join(appDir, filepath.FromSlash(c.File))); err == nil {
			out = append(out, c.Kind)
		}
	}
	return out
}
