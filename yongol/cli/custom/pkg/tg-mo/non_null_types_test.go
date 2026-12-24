//ff:func feature=tgmo type=test control=sequence
//ff:what nonNullTypes — null을 빼고 순서를 지킨다, 없으면 빈 값
package tgmo

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestNonNullTypes(t *testing.T) {
	if got := nonNullTypes(&openapi3.Types{openapi3.TypeNull, openapi3.TypeInteger, openapi3.TypeString}); !slices.Equal(got, []string{openapi3.TypeInteger, openapi3.TypeString}) {
		t.Fatalf("types: %v", got)
	}
	if got := nonNullTypes(&openapi3.Types{openapi3.TypeNull}); len(got) != 0 {
		t.Fatalf("only null: %v", got)
	}
}
