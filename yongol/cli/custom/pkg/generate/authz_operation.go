//ff:type feature=generate type=model
//ff:what authzOperation — 중계 전 인가 대상이 되는 OpenAPI 작업 하나
package generate

type authzOperation struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	OperationID string `json:"operation_id"`
}
