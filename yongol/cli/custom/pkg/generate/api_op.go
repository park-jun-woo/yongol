//ff:type feature=generate type=model
//ff:what apiOp — StrictServerInterface의 op 하나와 그 응답 타입들
package generate

// apiOp is one method of the generated StrictServerInterface (the Go name
// of an operationId) with its response types in status order.
type apiOp struct {
	Name      string
	Responses []apiResponse
}
