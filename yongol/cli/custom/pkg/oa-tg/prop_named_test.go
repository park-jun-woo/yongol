//ff:func feature=oatg type=test control=sequence
//ff:what propNamed — fold 맞춤으로 찾고, 없거나 풀리지 않은 참조면 nil
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestPropNamed(t *testing.T) {
	s := &openapi3.Schema{}
	props := openapi3.Schemas{"created_at": {Value: s}, "ref": {}}
	if propNamed(props, "created-at") != s || propNamed(props, "ref") != nil || propNamed(props, "nope") != nil || propNamed(nil, "x") != nil {
		t.Error("propNamed")
	}
}
