//ff:func feature=stoa type=test control=sequence
//ff:what requiredNames — 자기 required와 allOf 부분 것을 중복 없이 정렬, oneOf·anyOf 것은 넣지 않는다
package stoa

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestRequiredNames(t *testing.T) {
	s := openapi3.NewAllOfSchema(openapi3.NewObjectSchema().WithRequired([]string{"title", "body"}))
	s.Required = []string{"title"}
	s.OneOf = openapi3.SchemaRefs{{Value: openapi3.NewObjectSchema().WithRequired([]string{"kind"})}}
	s.AllOf = append(s.AllOf, &openapi3.SchemaRef{Ref: "#/x"})
	if got := requiredNames(s); !slices.Equal(got, []string{"body", "title"}) {
		t.Fatalf("%v", got)
	}
}
