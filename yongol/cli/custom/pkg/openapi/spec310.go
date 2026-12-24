//ff:func feature=openapi type=rule control=sequence
//ff:what spec310 — kin-openapi T.Validate를 OpenAPI 3.1(JSON Schema 2020-12) 의미로 돌려 OAV-001 진단으로
package openapi

import (
	"context"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// spec310 validates t as OpenAPI 3.1: IsOpenAPI31OrLater is passed
// explicitly, so the 3.1 rules (type arrays with "null", numeric
// exclusiveMinimum/Maximum, JSON Schema 2020-12 keywords) apply because
// this is the 3.1.0 set, not because kin-openapi guessed it from the
// document.
func spec310(path string, t *openapi3.T) []diagnostic.Diagnostic {
	return specDiagnostics(path, t.Validate(context.Background(), openapi3.EnableMultiError(), openapi3.IsOpenAPI31OrLater()))
}
