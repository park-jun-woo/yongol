//ff:func feature=features type=parser control=sequence
//ff:what decoder.report — 노드 위치에 parse 진단(check) 하나를 더한다
package features

import (
	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// report adds a parse diagnostic at node n.
func (d *decoder) report(n *yaml.Node, code, msg string) {
	d.diags = append(d.diags, diagnostic.Diagnostic{
		Pos:     d.pos(n),
		Phase:   diagnostic.PhaseParse,
		Code:    code,
		Level:   diagnostic.LevelCheck,
		Message: msg,
	})
}
