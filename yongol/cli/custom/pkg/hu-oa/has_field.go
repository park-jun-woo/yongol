//ff:func feature=huoa type=util control=sequence
//ff:what hasField — 원본 기록에 그 이름의 필드 위치가 있으면 참
package huoa

import "github.com/getkin/kin-openapi/openapi3"

// hasField reports whether o records the location of field name.
func hasField(o *openapi3.Origin, name string) bool {
	_, ok := o.Fields.Lookup(name)
	return ok
}
