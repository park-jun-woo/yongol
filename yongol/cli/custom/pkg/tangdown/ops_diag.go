//ff:func feature=tangdown type=util control=sequence
//ff:what opsDiag — YGV-033 진단 하나를 만든다
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// opsDiag is one YGV-033 check diagnostic at at.
func opsDiag(at diagnostic.Pos, msg string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: at, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeOpDocument, Message: msg, Advice: "Write one document services/<feature id>/<name>.md per features op and topic handle, its endpoint named after it"}
}
