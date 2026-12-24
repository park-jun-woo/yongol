//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.listed — 문자열 또는 목록을 받는 키(list 태그)에 목록이 적혔으면 짝 필드에 읽는다
package manifest

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// listed decodes n into the list twin of field i of struct v and reports
// true when n is a list and the field takes one: a string field tagged
// list:"<Field>" is written as one string or as a list of strings, and the
// list goes to that sibling field. The string field then stays empty.
func (d *decoder) listed(n *yaml.Node, path string, v reflect.Value, i int) bool {
	twin := v.Type().Field(i).Tag.Get("list")
	n = unalias(n)
	if twin == "" || n.Kind != yaml.SequenceNode {
		return false
	}
	d.sequence(n, path, v.FieldByName(twin))
	return true
}
