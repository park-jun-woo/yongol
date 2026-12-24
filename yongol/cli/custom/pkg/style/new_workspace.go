//ff:func feature=style type=util control=iteration dimension=1
//ff:what newWorkspace — 임시 폴더에 시트 사본을 원래 상대 경로대로 만든다
package style

import "path/filepath"

// newWorkspace copies every sheet of set under dir, at its path relative
// to set.Dir, and writes the copies.
func newWorkspace(set *Set, dir string) (*workspace, error) {
	w := &workspace{dir: dir, sheets: sheets(set), path: map[*Sheet]string{}, buf: map[*Sheet][]byte{}}
	for _, s := range w.sheets {
		w.path[s] = filepath.Join(dir, relPath(set.Dir, s.File))
		w.buf[s] = append([]byte(nil), s.src...)
	}
	return w, w.write()
}
