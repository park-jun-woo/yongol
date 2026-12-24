//ff:func feature=external type=parser control=sequence
//ff:what loadDoc — 바이트를 OpenAPI 3 문서로 파싱하고 검증한다(예시 값 검증은 끈다)
package external

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

// loadDoc parses data as an OpenAPI 3 document (YAML or JSON) and validates
// it with kin-openapi. Examples are not validated: they do not change the
// generated client, and real documents often carry stale ones. External
// $ref files are not followed.
func loadDoc(data []byte) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(data)
	if err != nil {
		return nil, fmt.Errorf("parse OpenAPI: %w", err)
	}
	if err := doc.Validate(loader.Context, openapi3.DisableExamplesValidation()); err != nil {
		return nil, fmt.Errorf("validate OpenAPI: %w", err)
	}
	return doc, nil
}
