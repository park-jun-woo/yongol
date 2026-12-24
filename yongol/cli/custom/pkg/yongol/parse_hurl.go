//ff:func feature=orchestrator type=parser control=sequence
//ff:what parseHurl — app 폴더에 tests/가 있으면 그 아래 .hurl을 모두 읽는다(없으면 시험 없음)
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseHurl reads every .hurl file under <appDir>/tests with
// hurl.ParseDir; an absent tests/ (presence) is no tests.
func parseHurl(appDir string, presence SSOTPresence) ([]hurl.File, []diagnostic.Diagnostic) {
	if presence == SSOTAbsent {
		return nil, nil
	}
	return hurl.ParseDir(filepath.Join(appDir, manifest.AppTestsDir))
}
