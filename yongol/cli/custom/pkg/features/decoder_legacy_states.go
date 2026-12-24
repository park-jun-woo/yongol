//ff:func feature=features type=parser control=iteration dimension=1
//ff:what decoder.legacyStates — 옛 목록 꼴 states에 FTP-008을 내고, 그 상태들로 새 꼴 예시를 조언에 적는다
package features

import (
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// legacyStates reports states written as a plain list of values, the old
// format. The advice spells the same states in the new form with empty
// next lists, to be filled from the state diagram.
func (d *decoder) legacyStates(n *yaml.Node, path string) {
	names := make([]string, 0, len(n.Content))
	for _, item := range n.Content {
		names = append(names, unalias(item).Value+": []")
	}
	d.diags = append(d.diags, diagnostic.Diagnostic{
		Pos:     d.pos(n),
		Phase:   diagnostic.PhaseParse,
		Code:    CodeStatesList,
		Level:   diagnostic.LevelCheck,
		Message: describe(path) + " is a list of states; it must map each state to the states it can move to next",
		Advice:  "Write {" + strings.Join(names, ", ") + "} with the initial state first, and list in each [] the states it moves to (from the state diagram); an empty list marks a final state",
	})
}
