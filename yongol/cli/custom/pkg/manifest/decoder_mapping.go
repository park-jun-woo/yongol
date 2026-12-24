//ff:func feature=manifest type=parser control=iteration dimension=1
//ff:what decoder.mapping — 맵 노드를 map[string]T로: 키마다 위치를 적고 값을 읽는다
package manifest

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// mapping decodes a mapping node into map v (string keys).
func (d *decoder) mapping(n *yaml.Node, path string, v reflect.Value) {
	if n.Kind != yaml.MappingNode {
		d.typeError(n, path, "a mapping")
		return
	}
	if v.IsNil() {
		v.Set(reflect.MakeMapWithSize(v.Type(), len(n.Content)/2))
	}
	seen := map[string]*yaml.Node{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i], n.Content[i+1]
		if !d.key(key, path, seen) {
			continue
		}
		elem := reflect.New(v.Type().Elem()).Elem()
		d.value(val, join(path, unalias(key).Value), elem)
		v.SetMapIndex(reflect.ValueOf(unalias(key).Value), elem)
	}
}
