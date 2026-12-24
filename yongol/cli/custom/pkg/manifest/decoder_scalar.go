//ff:func feature=manifest type=parser control=selection
//ff:what decoder.scalar — 스칼라 노드를 문자열·불·정수·실수로. YAML 태그가 맞지 않으면 타입 진단
package manifest

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// scalar decodes a scalar node into a string, bool, int or float field.
// The YAML tag must match: a number or a boolean is not silently turned
// into a string (quote it), and a string is not read as a number.
func (d *decoder) scalar(n *yaml.Node, path string, v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		d.tagged(n, path, v, "a string", "!!str")
	case reflect.Bool:
		d.tagged(n, path, v, "a boolean (true or false)", "!!bool")
	case reflect.Int:
		d.tagged(n, path, v, "an integer", "!!int")
	case reflect.Float64:
		d.tagged(n, path, v, "a number", "!!int", "!!float")
	default:
		d.typeError(n, path, "a value of Go kind "+v.Kind().String())
	}
}
