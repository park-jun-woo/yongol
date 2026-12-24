//ff:func feature=features type=parser control=iteration dimension=1
//ff:what decoder.structure — 맵 노드를 구조체 필드로: 모르는 키·중복 키·병합 키를 진단한다
package features

import (
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// structure decodes a mapping node into struct v by the fields' yaml tags.
func (d *decoder) structure(n *yaml.Node, path string, v reflect.Value) {
	if n.Kind != yaml.MappingNode {
		d.typeError(n, path, "a mapping")
		return
	}
	fields := fieldIndex(v.Type())
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i], n.Content[i+1]
		if !d.key(key, path, seen) {
			continue
		}
		name := unalias(key).Value
		idx, ok := fields[name]
		if !ok {
			d.report(key, CodeUnknownKey, "unknown key \""+name+"\" in "+describe(path)+"; known keys: "+strings.Join(knownKeys(fields), ", "))
			continue
		}
		if d.listed(val, join(path, name), v, idx) {
			continue
		}
		d.value(val, join(path, name), v.Field(idx))
	}
}
