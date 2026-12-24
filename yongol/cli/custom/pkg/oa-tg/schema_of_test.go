//ff:func feature=oatg type=test-helper control=sequence
//ff:what schemaOf — 시험용 JSON 스키마 원문을 kin-openapi 스키마로 읽는다
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// schemaOf decodes the JSON schema src, failing the test on an error.
func schemaOf(t *testing.T, src string) *openapi3.Schema {
	t.Helper()
	var s openapi3.Schema
	if err := s.UnmarshalJSON([]byte(src)); err != nil {
		t.Fatalf("schema %s: %v", src, err)
	}
	return &s
}
