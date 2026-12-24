//ff:func feature=tangdown type=util control=selection
//ff:what Document.packageKey — 문서가 속한 TANGDOWN 패키지 열쇠
package tangdown

import "path/filepath"

func (d *Document) packageKey() string {
	if d.MountedDir != "" {
		return d.MountedDir
	}
	return filepath.Dir(d.Path)
}
