//ff:func feature=tangdown type=parser control=sequence
//ff:what parseLaidOut — rules 안 파일 하나를 배치로 종류를 정해 파싱한다(배치 밖이면 YGP-002)
package tangdown

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseLaidOut parses the file at path under the services directory root as
// the kind its place gives, in the surface language locale. A file
// outside the layout is not parsed and gets one YGP-002 diagnostic.
func parseLaidOut(root, path, locale string) (*Document, []diagnostic.Diagnostic) {
	rel, _ := filepath.Rel(root, path)
	kind, ok := kindOf(filepath.ToSlash(rel))
	if !ok {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeLayout, Message: "file is outside the services layout: expected a Markdown file within services/", Advice: "Keep TANGDOWN Markdown under the app services/ directory"}}
	}
	d, ds := ParseFile(path, kind, locale)
	d.servicesRoot = root
	return d, ds
}
