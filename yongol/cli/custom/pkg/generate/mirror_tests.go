//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what mirrorTests — app마다 specs/<app>/tests의 *.hurl을 경로 그대로 arts/tests/<app>에 복사한다(레거시 hurl_mirror, 옛 파일은 지우지 않는다)
package generate

import (
	"io/fs"
	"path/filepath"
	"strings"
)

// mirrorTests copies, for every app of apps, every .hurl file (extension
// in any case) under <specs>/<app>/tests to the same relative path under
// <arts>/tests/<app>, as the legacy hurl_mirror.MirrorSpecsTests did for
// one tests folder, and returns how many. Unlike the legacy it does not
// prune arts/tests: yongl gen never removes a file. An app without tests/
// copies nothing.
func mirrorTests(specs, arts string, apps []string) (int, error) {
	n := 0
	for _, app := range apps {
		src := filepath.Join(specs, app, "tests")
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".hurl") {
				return err
			}
			rel, _ := filepath.Rel(src, path)
			n++
			return copyFile(path, filepath.Join(arts, "tests", app, rel))
		})
		if err != nil && !isNotExist(err) {
			return n, err
		}
	}
	return n, nil
}
