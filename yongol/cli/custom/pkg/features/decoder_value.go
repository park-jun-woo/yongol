//ff:func feature=features type=parser control=selection
//ff:what decoder.value — 노드를 Go 값으로: 별칭을 풀고 null은 비워 두고 상태 맵·포인터·구조체·맵·목록·스칼라로 나눈다
package features

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// value decodes n into v (settable). A null node leaves v at its zero value:
// "data:" with nothing after it is the same as no data. Table.States is a
// list in Go but a mapping in YAML, so it has its own decoder. A pointer
// field (Op.Transaction) stays nil when the key is missing or null and
// otherwise points to the decoded value, so "not written" and "false"
// differ.
func (d *decoder) value(n *yaml.Node, path string, v reflect.Value) {
	n = unalias(n)
	if n.Kind == yaml.ScalarNode && n.Tag == "!!null" {
		return
	}
	switch {
	case v.Type() == stateListType:
		d.states(n, path, v)
	case v.Kind() == reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		d.value(n, path, p.Elem())
		v.Set(p)
	case v.Kind() == reflect.Struct:
		d.structure(n, path, v)
	case v.Kind() == reflect.Map:
		d.mapping(n, path, v)
	case v.Kind() == reflect.Slice:
		d.sequence(n, path, v)
	default:
		d.scalar(n, path, v)
	}
}
