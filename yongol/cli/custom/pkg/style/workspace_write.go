//ff:func feature=style type=util control=iteration dimension=1
//ff:what workspace.write — 작업 사본을 모두 임시 폴더에 쓴다
package style

import (
	"os"
	"path/filepath"
)

// write writes every working copy to its temporary path.
func (w *workspace) write() error {
	for _, s := range w.sheets {
		if err := os.MkdirAll(filepath.Dir(w.path[s]), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(w.path[s], w.buf[s], 0o644); err != nil {
			return err
		}
	}
	return nil
}
