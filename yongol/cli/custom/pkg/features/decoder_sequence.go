//ff:func feature=features type=parser control=iteration dimension=1
//ff:what decoder.sequence — 목록 노드를 슬라이스로: 항목마다 위치를 적고 값을 읽는다
package features

import (
	"reflect"
	"strconv"

	"gopkg.in/yaml.v3"
)

// sequence decodes a sequence node into slice v.
func (d *decoder) sequence(n *yaml.Node, path string, v reflect.Value) {
	if n.Kind != yaml.SequenceNode {
		d.typeError(n, path, "a list")
		return
	}
	s := reflect.MakeSlice(v.Type(), len(n.Content), len(n.Content))
	for i, item := range n.Content {
		p := path + "[" + strconv.Itoa(i) + "]"
		d.src.Positions[p] = d.pos(item)
		d.value(item, p, s.Index(i))
	}
	v.Set(s)
}
