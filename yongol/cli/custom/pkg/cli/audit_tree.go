//ff:func feature=cli type=util control=sequence
//ff:what auditTree — 루트 아래 모든 폴더와 일반 파일의 slash 상대 경로 → 정보. 링크·특수 파일·거부할 경로는 오류
package cli

import (
	"fmt"
	"io/fs"
	"os"
)

// auditTree lists r, itself included as ".", without following links.
func auditTree(r *os.Root, homes []string) (map[string]fs.FileInfo, error) {
	tree := map[string]fs.FileInfo{}
	err := fs.WalkDir(r.FS(), ".", func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := auditPath(name, homes); err != nil {
			return err
		}
		info, err := r.Lstat(name)
		if err != nil {
			return err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("audit: %q is a link or special file", name)
		}
		tree[name] = info
		return nil
	})
	return tree, err
}
