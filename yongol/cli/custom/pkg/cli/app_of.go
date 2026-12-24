//ff:func feature=cli type=util control=iteration dimension=1
//ff:what appOf — 파일이 든 app 폴더 이름(specs 바로 아래 첫 폴더가 apps 중 하나일 때). 공용 SSOT나 파일 없음은 ""
package cli

import (
	"path/filepath"
	"slices"
	"strings"
)

// appOf names the app folder of apps that file lies in (the first folder
// of file below specs), "" when it lies in none (a shared SSOT such as
// manifest.yaml, dbs/ or internal/, or no file).
func appOf(specs, file string, apps []string) string {
	rel, err := filepath.Rel(specs, file)
	if file == "" || err != nil {
		return ""
	}
	first, _, nested := strings.Cut(filepath.ToSlash(rel), "/")
	if !nested || !slices.Contains(apps, first) {
		return ""
	}
	return first
}
