//ff:func feature=features type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 Parse한다. 읽지 못하면 FTP-001
package features

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads and parses the features file at path.
func ParseFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: err.Error()}}
	}
	return Parse(path, data)
}
