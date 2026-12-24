//ff:func feature=cli type=engine control=iteration dimension=1
//ff:what Attach the diagnostic code and level to source-positioned findings.
package ground

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

type positionedFinding struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}

func Positioned[F ~struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}](code string, findings []F) []diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(code)
	out := make([]diagnostic.Diagnostic, len(findings))
	for i, item := range findings {
		f := positionedFinding(item)
		out[i] = diagnostic.Diagnostic{Pos: f.Pos, Phase: diagnostic.PhaseValidate, Code: code, Level: level, Message: f.Message, Advice: f.Advice}
	}
	return out
}
