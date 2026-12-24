//ff:func feature=openapi type=test-helper control=sequence
//ff:what extOrigin — 키가 line:1이고 필드 하나의 위치가 있는 시험용 Origin
package openapi

import "github.com/getkin/kin-openapi/openapi3"

// extOrigin returns an origin whose key is at line:1 and whose only field
// location is name at line+1:3.
func extOrigin(line int, name string) *openapi3.Origin {
	return &openapi3.Origin{
		Key:    &openapi3.Location{File: "f.yaml", Line: line, Column: 1},
		Fields: openapi3.FieldLocations{{File: "f.yaml", Line: line + 1, Column: 3, Name: name}},
	}
}
