//ff:func feature=features type=parser control=selection
//ff:what decoder.scalar — 스칼라 노드를 문자열·불로. YAML 태그가 맞지 않으면 타입 진단
package features

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// scalar decodes a scalar node into a string or bool field. The YAML tag
// must match: a number or a boolean is not silently turned into a string
// (quote it), and "yes" is not read as true.
func (d *decoder) scalar(n *yaml.Node, path string, v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		d.tagged(n, path, v, "a string", "!!str")
	case reflect.Bool:
		d.tagged(n, path, v, "a boolean (true or false)", "!!bool")
	default:
		d.typeError(n, path, "a value of Go kind "+v.Kind().String())
	}
}
