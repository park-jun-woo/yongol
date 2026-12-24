//ff:type feature=oatg type=model
//ff:what answer — op 문서의 응답 do 하나(op, 함수 이름, 응답 상태, 본문 키, 키를 모르는지, 위치)
package oatg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// answer is one response do of an operation document: response.JSON
// (Status is the operation's success status, 0 when it declares no 2xx),
// response.JSONStatus with a status literal, or response.NoContent (204).
// Keys are the body keys in source order; Opaque is true when the body is
// not an object literal, so its keys are unknown. Pos is the response
// function reference.
type answer struct {
	Op     *operation
	Func   string
	Status int
	Keys   []key
	Opaque bool
	Pos    diagnostic.Pos
}
