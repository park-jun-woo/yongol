//ff:func feature=openapi type=test control=sequence
//ff:what sharedMethods — 두 path item에 함께 있는 메서드만 정렬해서
package openapi

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSharedMethods(t *testing.T) {
	op := &openapi3.Operation{}
	a := &openapi3.PathItem{Get: op, Post: op, Delete: op}
	b := &openapi3.PathItem{Post: op, Delete: op, Put: op}
	if got := sharedMethods(a, b); !slices.Equal(got, []string{"DELETE", "POST"}) {
		t.Errorf("got %v", got)
	}
	if got := sharedMethods(a, &openapi3.PathItem{}); len(got) != 0 {
		t.Errorf("empty: got %v", got)
	}
}
