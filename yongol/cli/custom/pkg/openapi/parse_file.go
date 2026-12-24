//ff:func feature=openapi type=parser control=sequence
//ff:what ParseFile — 파일을 읽어 Parse한다. 읽지 못하면 OAP-001
package openapi

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile reads and parses the OpenAPI file at path.
func ParseFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Document{File: path}, []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRead, Message: err.Error()}}
	}
	return Parse(path, data)
}
