//ff:func feature=generate type=test-helper control=sequence
//ff:what loadOpenAPI — 시험용 OpenAPI 문서를 kin-openapi로 읽는다
package generate

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// loadOpenAPI loads an OpenAPI document from src.
func loadOpenAPI(t *testing.T, src string) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}
