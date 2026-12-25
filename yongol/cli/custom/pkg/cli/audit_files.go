//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditFiles — 배포 전용 ROOT의 일반 파일 전부를 slash 상대 경로 순서로 SHA-256과 함께. 빈 루트·링크·특수 파일·비밀·개인 경로·읽는 도중의 변경은 오류
package cli

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// auditFiles hashes every regular file below root, sorted by slash path. It
// lists the tree before and after hashing, so a change made anywhere in it
// meanwhile fails the audit instead of yielding a mixed result.
func auditFiles(root string) ([]auditFile, error) {
	if root == "" {
		return nil, errors.New("empty audit ROOT path")
	}
	// Clean drops a trailing slash, through which Lstat would follow a link.
	before, err := os.Lstat(filepath.Clean(root))
	if err != nil {
		return nil, err
	}
	if !before.IsDir() {
		return nil, fmt.Errorf("audit ROOT %s is not a directory", root)
	}
	homes, err := auditHomes()
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	tree, err := auditTree(r, homes)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(before, tree["."]) {
		return nil, fmt.Errorf("audit ROOT %s changed while it was opened", root)
	}
	var files []auditFile
	for _, name := range slices.Sorted(maps.Keys(tree)) {
		if tree[name].IsDir() {
			continue
		}
		sum, err := auditHash(r, name, tree[name], homes)
		if err != nil {
			return nil, err
		}
		files = append(files, auditFile{Path: name, SHA256: sum})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("audit ROOT %s holds no files", root)
	}
	again, err := auditTree(r, homes)
	if err != nil {
		return nil, err
	}
	if !maps.EqualFunc(tree, again, sameInfo) {
		return nil, fmt.Errorf("audit ROOT %s changed while it was read", root)
	}
	return files, nil
}
