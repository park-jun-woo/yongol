//ff:func feature=tangdown type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 locale(ko·en)로 Parse한다. 못 읽으면 YGP-001
package tangdown

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads path and parses it as a document of kind in the
// surface language locale (see Parse). A read error
// is one YGP-001 diagnostic and a document with no source.
func ParseFile(path string, kind Kind, locale string) (*Document, []diagnostic.Diagnostic) {
	src, err := os.ReadFile(path)
	if err != nil {
		d := &Document{Path: path, Kind: kind}
		return d, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()}}
	}
	return Parse(path, src, kind, locale)
}
