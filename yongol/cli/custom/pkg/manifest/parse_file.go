//ff:func feature=manifest type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 Parse한다. 읽지 못하면 MFP-001
package manifest

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads and parses the manifest file at path.
func ParseFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Code: CodeRead, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Message: err.Error()}}
	}
	return Parse(path, data)
}
