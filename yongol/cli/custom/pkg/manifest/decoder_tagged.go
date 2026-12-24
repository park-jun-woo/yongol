//ff:func feature=manifest type=parser control=iteration dimension=1
//ff:what decoder.tagged — 스칼라 노드의 태그가 허용 태그 중 하나면 yaml.v3로 값에 넣는다
package manifest

import (
	"reflect"

	"gopkg.in/yaml.v3"
)

// tagged decodes scalar n into v when its resolved tag is one of tags.
// yaml.v3 does the conversion (number formats, overflow).
func (d *decoder) tagged(n *yaml.Node, path string, v reflect.Value, want string, tags ...string) {
	for _, t := range tags {
		if n.Kind != yaml.ScalarNode || n.Tag != t {
			continue
		}
		if err := n.Decode(v.Addr().Interface()); err != nil {
			d.report(n, CodeType, describe(path)+": "+err.Error())
		}
		return
	}
	d.typeError(n, path, want)
}
