//ff:func feature=manifest type=parser control=iteration dimension=1
//ff:what structure — 매핑 노드를 구조체로(yaml 태그 기준). manifest 루트의 kebab 이름 모르는 키는 app 블록(appBlock)
package manifest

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
		if !ok && d.appBlock(path, name, val, v) {
			continue
		}
		if !ok {
			d.advise(key, CodeUnknownKey, "unknown key \""+name+"\" in "+describe(path)+"; known keys: "+strings.Join(knownKeys(fields), ", "), retiredKeys[join(path, name)])
			continue
		}
		if d.listed(val, join(path, name), v, idx) {
			continue
		}
		d.value(val, join(path, name), v.Field(idx))
	}
}
