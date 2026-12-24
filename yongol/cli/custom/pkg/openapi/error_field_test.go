//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what errorField — 오류 종류마다 가리키는 필드 이름, 해당 없으면 ""
package openapi

import (
	"errors"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestErrorField(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&openapi3.ExtraSiblingFieldsError{Fields: []string{"operationID", "x"}}, "operationID"},
		{&openapi3.EitherFieldRequiredError{Fields: []string{"a", "b"}}, "a"},
		{&openapi3.ExactlyOneFieldError{Fields: []string{"c"}}, "c"},
		{&openapi3.RequiredFieldError{Field: "info.version"}, "version"},
		{&openapi3.RequiredFieldError{Field: "openapi"}, "openapi"},
		{&openapi3.ForbiddenFieldError{Field: "allowEmptyValue"}, "allowEmptyValue"},
		{&openapi3.FieldVersionMismatchError{Field: "webhooks"}, "webhooks"},
		{&openapi3.SchemaValueError{ValueKind: "example"}, "example"},
		{&openapi3.SchemaTypeError{Type: "strin"}, "type"},
		{&openapi3.InvalidSecuritySchemeTypeError{Type: "x"}, "type"},
		{&openapi3.SchemaPatternRegexError{Pattern: "("}, "pattern"},
		{&openapi3.SchemaMultipleOfNotPositiveError{}, "multipleOf"},
		{&openapi3.InvalidHTTPSchemeError{Scheme: "x"}, "scheme"},
		{&openapi3.APIKeyInInvalidError{Value: "x"}, "in"},
		{&openapi3.InvalidParameterInError{Value: "x"}, "in"},
		{&openapi3.ServerURLTemplateError{URL: "x"}, "url"},
		{&openapi3.DuplicateOperationIDError{OperationID: "A"}, "operationId"},
		{errors.New("other"), ""},
	}
	for _, c := range cases {
		if got := errorField(c.err); got != c.want {
			t.Errorf("%T: got %q, want %q", c.err, got, c.want)
		}
	}
}
