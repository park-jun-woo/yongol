//ff:func feature=cli type=util control=iteration dimension=1
//ff:what checkArtsChildren — tests에는 Hurl 파일만, frontend에는 앱별 생성 폴더만 허용
package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func checkArtsChildren(dir, kind string) error {
	if kind == "tests" {
		return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || (d.Type().IsRegular() && strings.EqualFold(filepath.Ext(p), ".hurl")) {
				return nil
			}
			return fmt.Errorf("ARTS contains unrecognized test content in %s", dir)
		})
	}
	apps, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, app := range apps {
		if !app.IsDir() {
			return fmt.Errorf("ARTS contains unrecognized frontend content in %s", dir)
		}
		for _, file := range []string{"package.json", "index.html"} {
			info, err := os.Lstat(filepath.Join(dir, app.Name(), file))
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("ARTS contains unrecognized frontend app in %s", dir)
			}
		}
	}
	return nil
}
