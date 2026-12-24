//ff:func feature=openapi type=parser control=selection
//ff:what errorField — 검증 오류가 가리키는 필드 이름(없으면 "")
package openapi

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// errorField names the field of the offending element a validation error
// is about, so the diagnostic can point at that key instead of the
// element. "" when the error is about the element as a whole.
func errorField(err error) string {
	switch e := err.(type) {
	case *openapi3.ExtraSiblingFieldsError:
		return firstOf(e.Fields)
	case *openapi3.EitherFieldRequiredError:
		return firstOf(e.Fields)
	case *openapi3.ExactlyOneFieldError:
		return firstOf(e.Fields)
	case *openapi3.RequiredFieldError:
		return e.Field[strings.LastIndex(e.Field, ".")+1:]
	case *openapi3.ForbiddenFieldError:
		return e.Field
	case *openapi3.FieldVersionMismatchError:
		return e.Field
	case *openapi3.SchemaValueError:
		return e.ValueKind
	case *openapi3.SchemaTypeError, *openapi3.InvalidSecuritySchemeTypeError:
		return "type"
	case *openapi3.SchemaPatternRegexError:
		return "pattern"
	case *openapi3.SchemaMultipleOfNotPositiveError:
		return "multipleOf"
	case *openapi3.InvalidHTTPSchemeError:
		return "scheme"
	case *openapi3.APIKeyInInvalidError, *openapi3.InvalidParameterInError:
		return "in"
	case *openapi3.ServerURLTemplateError:
		return "url"
	case *openapi3.DuplicateOperationIDError:
		return "operationId"
	default:
		return ""
	}
}
