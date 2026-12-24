//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what hasAppItem — 폴더에 app 항목(api/·services/·frontend/·style.css·tests/·features.yaml)이 하나라도 있는지
package manifest

import (
	"os"
	"path/filepath"
)

// hasAppItem reports whether dir holds any app entry (appItems).
func hasAppItem(dir string) bool {
	for _, item := range appItems {
		if _, err := os.Stat(filepath.Join(dir, item)); err == nil {
			return true
		}
	}
	return false
}
