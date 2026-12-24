//ff:func feature=style type=util control=sequence
//ff:what sharedPath — 앱 시트 경로(Layout.Shared, 비었으면 <앱 폴더>/style.css)
package style

import (
	"cmp"
	"path/filepath"
)

// sharedPath returns the path of the app's sheet: Shared relative to
// appDir, or <appDir>/style.css when Shared is empty.
func (l Layout) sharedPath(appDir string) string {
	return filepath.Join(appDir, cmp.Or(l.Shared, FileName))
}
