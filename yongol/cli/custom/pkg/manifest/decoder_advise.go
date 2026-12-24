//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.advise — 노드 위치에 안내(Advice)가 붙은 parse 진단(check) 하나를 더한다
package manifest

import (
	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// advise adds a parse diagnostic at node n with advice ("" for none).
func (d *decoder) advise(n *yaml.Node, code, msg, advice string) {
	d.diags = append(d.diags, diagnostic.Diagnostic{
		Pos:     d.pos(n),
		Phase:   diagnostic.PhaseParse,
		Code:    code,
		Level:   diagnostic.LevelCheck,
		Message: msg,
		Advice:  advice,
	})
}
