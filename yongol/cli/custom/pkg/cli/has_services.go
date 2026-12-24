//ff:func feature=cli type=util control=sequence
//ff:what hasServices — app 폴더에 services/ 폴더가 있는지. 없으면 YGP-002 진단(stat 오류 원문은 Basis)
package cli

import (
	"os"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// hasServices returns nil when dir holds a services directory, else one
// YGP-002 diagnostic at dir; the stat error, if any, is kept in Basis.
func hasServices(dir string) []diagnostic.Diagnostic {
	info, err := os.Stat(filepath.Join(dir, tangdown.ServicesDir))
	if err == nil && info.IsDir() {
		return nil
	}
	d := layoutDiag(dir, dir+" has no "+tangdown.ServicesDir+"/ directory (give services/, the app folder holding it, or the specs directory)")
	if err != nil {
		d.Basis = []string{err.Error()}
	}
	return []diagnostic.Diagnostic{d}
}
