//ff:func feature=ftoa type=util control=sequence
//ff:what hasField — Origin에 그 필드 위치가 적혀 있으면 참
package ftoa

import "github.com/getkin/kin-openapi/openapi3"

// hasField reports whether o records the location of field name.
func hasField(o *openapi3.Origin, name string) bool {
	_, ok := o.Fields.Lookup(name)
	return ok
}
