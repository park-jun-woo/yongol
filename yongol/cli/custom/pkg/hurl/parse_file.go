//ff:func feature=hurl type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 Parse한다. 읽지 못하면 HUP-001
package hurl

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads and parses the .hurl file at path. An unreadable file
// gives a file without entries and one HUP-001 diagnostic.
func ParseFile(path string) (*File, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return &File{Path: path}, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: err.Error()}}
	}
	return Parse(path, data)
}
