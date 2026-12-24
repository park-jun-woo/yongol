//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.report — 노드 위치에 안내 없는 parse 진단(check) 하나를 더한다
package manifest

import "gopkg.in/yaml.v3"

// report adds a parse diagnostic without advice at node n.
func (d *decoder) report(n *yaml.Node, code, msg string) {
	d.advise(n, code, msg, "")
}
