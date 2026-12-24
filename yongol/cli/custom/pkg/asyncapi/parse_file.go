//ff:func feature=asyncapi type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 parse한다. 읽지 못하면 AAP-001
package asyncapi

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads the AsyncAPI document at path and checks it on its own:
// strict YAML, the official AsyncAPI 3.1.0 JSON Schema, then the subset
// yongol reads. A ws or wss server is this app's own. The Document is nil whenever there is a diagnostic. A stage
// that finds problems ends the run, so later stages never report the
// consequences of an earlier one.
func ParseFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()}}
	}
	return parse(path, data)
}
