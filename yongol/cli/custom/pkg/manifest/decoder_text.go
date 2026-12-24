//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.text — 문자열 스칼라를 TextUnmarshaler(Claim 등)로 읽는다
package manifest

import (
	"encoding"
	"reflect"

	"gopkg.in/yaml.v3"
)

// text decodes a string scalar through the value's UnmarshalText (Claim).
func (d *decoder) text(n *yaml.Node, path string, v reflect.Value) {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
		d.typeError(n, path, "a string")
		return
	}
	u := v.Addr().Interface().(encoding.TextUnmarshaler)
	if err := u.UnmarshalText([]byte(n.Value)); err != nil {
		d.report(n, CodeClaim, describe(path)+": "+err.Error())
	}
}
