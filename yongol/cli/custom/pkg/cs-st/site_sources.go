//ff:func feature=csst type=util control=iteration dimension=1
//ff:what siteSources — 한 사이트의 컴포넌트 구현(.tsx)과 공유 모듈(_*.ts·_*.tsx) 글을 경로 순으로 읽는다(못 읽는 파일은 건너뛴다)
package csst

import (
	"os"
	"slices"

	"github.com/park-jun-woo/stml"
)

// siteSources reads the text of every component implementation and shared
// module of site, in path order. A file that cannot be read is skipped:
// reading components/ is reported by the STML parse (STP-001).
func siteSources(site *stml.Site) []string {
	var paths []string
	for _, c := range site.Components {
		if c.TSX != "" {
			paths = append(paths, c.TSX)
		}
	}
	slices.Sort(paths)
	var out []string
	for _, p := range append(paths, site.Shared...) {
		if b, err := os.ReadFile(p); err == nil {
			out = append(out, string(b))
		}
	}
	return out
}
