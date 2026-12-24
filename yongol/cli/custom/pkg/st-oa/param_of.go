//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what paramOf — op의 경로·쿼리 매개변수 하나(이름으로). 헤더·쿠키는 data-in으로 채우지 않는다
package stoa

import "github.com/getkin/kin-openapi/openapi3"

// paramOf finds the path or query parameter name of o (path item
// parameters included); nil when there is none. Header and cookie
// parameters are not data-in arguments.
func paramOf(o operation, name string) *openapi3.Parameter {
	for _, p := range opParams(o) {
		if p.Name == name && (p.In == openapi3.ParameterInPath || p.In == openapi3.ParameterInQuery) {
			return p
		}
	}
	return nil
}
