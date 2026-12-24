//ff:func feature=tangdown type=util control=iteration dimension=1 pattern=recursive
//ff:what listFiles — 디렉터리 아래 모든 파일 경로를 이름 순으로 모은다(못 읽는 디렉터리는 오류로 모으고 계속)
package tangdown

import (
	"os"
	"path/filepath"
)

// listFiles returns every regular file under dir, depth first in name
// order, and one error for each directory it cannot read. A directory it
// cannot read is skipped and the walk goes on, so one unreadable
// directory hides no other file.
func listFiles(dir string) ([]string, []error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, []error{err}
	}
	var out []string
	var errs []error
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if !e.IsDir() {
			out = append(out, path)
			continue
		}
		sub, subErrs := listFiles(path)
		out = append(out, sub...)
		errs = append(errs, subErrs...)
	}
	return out, errs
}
