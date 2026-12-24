//ff:func feature=hurl type=util control=sequence
//ff:what variableUses — 파싱한 값(항목·응답 등) 안에서 읽는 변수 이름 집합({{이름}} 자리표시자와 variable 질의)
package hurl

import "reflect"

// variableUses returns the names of the variables v reads: every
// placeholder that is not a function ({{name}}) and the literal name of
// every variable query (variable "name"), wherever they sit in the model.
func variableUses(v any) map[string]bool {
	out := map[string]bool{}
	addUses(reflect.ValueOf(v), out)
	return out
}
