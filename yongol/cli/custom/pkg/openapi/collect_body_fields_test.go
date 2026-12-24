//ff:func feature=openapi type=test control=sequence
//ff:what collectBodyFields — 이미 본 스키마와 nil은 건너뛰고, 중첩 property까지 모은다
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestCollectBodyFields(t *testing.T) {
	inner := &openapi3.Schema{Properties: openapi3.Schemas{"email": openapi3.NewStringSchema().NewRef()}}
	outer := &openapi3.Schema{Properties: openapi3.Schemas{"user": inner.NewRef()}}
	seen := map[*openapi3.Schema]bool{}
	got := collectBodyFields(outer.NewRef(), seen, nil)
	got = collectBodyFields(outer.NewRef(), seen, got)
	got = collectBodyFields(nil, seen, got)
	if len(got) != 2 || got[0].name != "user" || got[1].name != "email" {
		t.Errorf("got %v", got)
	}
}
