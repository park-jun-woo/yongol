//ff:func feature=manifest type=parser control=selection
//ff:what decoder.value — 노드를 Go 값으로: 별칭을 풀고 null은 비워 두고 종류별로 나눈다
package manifest

import (
	"encoding"
	"reflect"

	"gopkg.in/yaml.v3"
)

var textUnmarshaler = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()

// value decodes n into v (settable). A null node leaves v at its zero value:
// an unset optional block stays nil.
func (d *decoder) value(n *yaml.Node, path string, v reflect.Value) {
	n = unalias(n)
	if n.Kind == yaml.ScalarNode && n.Tag == "!!null" {
		return
	}
	switch {
	case reflect.PointerTo(v.Type()).Implements(textUnmarshaler):
		d.text(n, path, v)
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
