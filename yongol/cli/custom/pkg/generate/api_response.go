//ff:type feature=generate type=model
//ff:what apiResponse — oapi-codegen이 만든 op 응답 타입 하나(상태, 타입 이름, JSON 본문 여부)
package generate

// apiResponse is one response type oapi-codegen generated for an
// operation: <Op><Status>JSONResponse (Body) or <Op><Status>Response (no
// content).
type apiResponse struct {
	Status int
	Type   string
	Body   bool
}
