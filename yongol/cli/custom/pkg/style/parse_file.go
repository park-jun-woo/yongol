//ff:func feature=style type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 Parse한다. 읽지 못하면 CSP-001
package style

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads and parses the style sheet at path.
func ParseFile(path string) (*Sheet, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()}}
	}
	return Parse(path, data)
}
