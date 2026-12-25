//ff:func feature=generate type=parser control=sequence
//ff:what mobileCustom — app의 custom/<플랫폼> 아래 그 확장자의 소스를 원본 바이트로 읽는다. 폴더가 없으면 없음, 심볼릭 링크·일반 파일이 아닌 것·대소문자만 다른 경로는 오류
package generate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// mobileCustom reads the files ending in ext under custom/<target> of the
// app folder app, by slash path. Other files are left alone. A symbolic
// link anywhere on the way is refused, since it could lead out of the
// specs, and so are two paths that are one file on a disk that ignores
// case.
func mobileCustom(app, target, ext string) (map[string][]byte, error) {
	custom := filepath.Join(app, "custom")
	root := filepath.Join(custom, target)
	for _, dir := range []string{custom, root} {
		st, err := os.Lstat(dir)
		if isNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			return nil, fmt.Errorf("%s: mobile: not a folder (symbolic links are refused)", dir)
		}
	}
	files := map[string][]byte{}
	folded := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s: mobile: symbolic links are refused", path)
		}
		if d.IsDir() || filepath.Ext(path) != ext {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: mobile: not a regular file", path)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if other, ok := folded[strings.ToLower(rel)]; ok {
			return fmt.Errorf("%s: mobile: differs from %s in letter case only", path, other)
		}
		folded[strings.ToLower(rel)] = rel
		files[rel], err = os.ReadFile(path)
		return err
	})
	return files, err
}
