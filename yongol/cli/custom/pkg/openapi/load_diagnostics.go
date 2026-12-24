//ff:func feature=openapi type=parser control=selection
//ff:what loadDiagnostics — kin-openapi 적재 오류를 OAP-003/002/004 진단으로(위치는 원문에서 찾는다)
package openapi

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// loadDiagnostics turns a kin-openapi load error into diagnostics. The
// loader's errors are plain strings without positions, so the position is
// recovered from the source: a $ref error is reported at every "$ref" in
// the file that names the failing reference, a YAML error at the line (and,
// when the message names a JSON pointer, the key) it reports. The
// message is kin-openapi's error text, unchanged.
func loadDiagnostics(path string, data []byte, err error) []diagnostic.Diagnostic {
	msg := err.Error()
	switch {
	case refInMessage(msg) != "":
		return refDiagnostics(path, data, refInMessage(msg), msg)
	case strings.Contains(msg, "yaml") || strings.Contains(msg, "unmarshal"):
		return []diagnostic.Diagnostic{{Pos: syntaxPos(path, data, msg), Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeSyntax, Message: msg}}
	default:
		return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeLoad, Message: msg}}
	}
}
