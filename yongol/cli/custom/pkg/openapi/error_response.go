//ff:type feature=openapi type=model
//ff:what errorResponse — operation이 선언한 오류 응답 하나(상태 키, 메시지에 쓰는 이름, 응답)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// errorResponse is one response an operation declares for an error status
// (isErrorStatus): its status key, its name in a message ("the 404
// response of GetUser (GET /users/{id})") and the response itself.
type errorResponse struct {
	key   string
	label string
	ref   *openapi3.ResponseRef
}
