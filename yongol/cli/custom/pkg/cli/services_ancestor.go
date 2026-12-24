//ff:func feature=cli type=util control=iteration dimension=1
//ff:what servicesAncestor — 파일 위로 올라가며 가장 가까운 services 폴더를 찾는다(없으면 "")
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// servicesAncestor returns the nearest directory named services above the
// cleaned file path, or "" when there is none.
func servicesAncestor(file string) string {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if filepath.Base(dir) == tangdown.ServicesDir {
			return dir
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
	}
}
