//ff:type feature=openapi type=model
//ff:what Document — openapi.yaml 하나의 파싱 결과(kin-openapi 모델, 모든 요소에 원문 위치)
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// Document is one parsed OpenAPI file. T is the kin-openapi model itself,
// not a copy: generators and rules read the same fields they always did.
// It was loaded with Loader.IncludeOrigin, so every element carries its
// source position in Origin (file, line, column; external $ref targets
// keep their own file). Use PosOf to turn one into a Pos (its column is
// kin-openapi's character count, see PosOf). T is nil when
// the file declares an openapi version without a rule set (OAP-005) or
// could not be loaded; a loaded T always has OpenAPI "3.1.0".
type Document struct {
	File string
	T    *openapi3.T
}
