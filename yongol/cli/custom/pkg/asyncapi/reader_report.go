//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.report — 노드 위치에 check 진단 하나를 더한다
package asyncapi

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

func (r *reader) report(code string, n *yaml.Node, msg, advice string) {
	phase := diagnostic.PhaseValidate
	if code[2] == 'P' {
		phase = diagnostic.PhaseParse
	}
	r.diags = append(r.diags, diagnostic.Diagnostic{Pos: r.pos(n), Phase: phase, Level: diagnostic.LevelCheck, Code: code, Message: msg, Advice: advice})
}
