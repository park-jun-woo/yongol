//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what ParseDir — specs/services 아래 문서를 모두 locale(ko·en, manifest backend.tangdown)로 파싱한다(배치 밖 파일은 YGP-002, 못 읽는 디렉터리마다 YGP-001, services 없으면 빈 Set)
package tangdown

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseDir parses every file under <specsDir>/services in path order,
// all in the one surface language locale (see Parse). A missing services
// directory gives an empty Set (the SSOT is absent). Files
// outside the layout (GRAMMAR.md) are reported (YGP-002), not dropped
// silently; every unreadable directory is one YGP-001 at that directory,
// and the files of the others are still parsed.
func ParseDir(specsDir, locale string) (*Set, []diagnostic.Diagnostic) {
	root := filepath.Join(specsDir, ServicesDir)
	set := &Set{}
	files, errs := listFiles(root)
	if len(errs) == 1 && errPath(errs[0], "") == root && errors.Is(errs[0], fs.ErrNotExist) {
		// Windows can report a regular file in place of a directory
		// as file-not-found. Only a genuinely absent root is optional.
		if _, err := os.Lstat(root); errors.Is(err, fs.ErrNotExist) {
			return set, nil
		}
	}
	var diags []diagnostic.Diagnostic
	for _, err := range errs {
		diags = append(diags, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: errPath(err, root)}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()})
	}
	for _, path := range files {
		doc, ds := parseLaidOut(root, path, locale)
		if doc != nil {
			set.Docs = append(set.Docs, doc)
		}
		diags = append(diags, ds...)
	}
	return set, diags
}
