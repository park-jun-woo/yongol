//ff:func feature=ftoa type=test control=sequence
//ff:what anonymous — operation 보안을 적었으면(security: [] 포함) 그것, 아니면 문서 전역. 빈 요구 {}가 든 목록은 익명이 아니다
package ftoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestAnonymous(t *testing.T) {
	bearer := openapi3.SecurityRequirements{{"bearerAuth": {}}}
	none := openapi3.SecurityRequirements{}
	optional := openapi3.SecurityRequirements{{}}
	global := &openapi3.T{Security: bearer}
	if anonymous(global, &openapi3.Operation{}) || !anonymous(global, &openapi3.Operation{Security: &none}) || anonymous(global, &openapi3.Operation{Security: &optional}) {
		t.Fatal("global security")
	}
	if !anonymous(&openapi3.T{}, &openapi3.Operation{}) || anonymous(&openapi3.T{}, &openapi3.Operation{Security: &bearer}) {
		t.Fatal("no global security")
	}
}
