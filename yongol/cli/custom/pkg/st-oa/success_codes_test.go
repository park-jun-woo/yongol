//ff:func feature=stoa type=test control=sequence
//ff:what successCodes — 200·201·202 먼저, 나머지 2xx는 이름 순, 2xx 아닌 것은 뺀다
package stoa

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestSuccessCodes(t *testing.T) {
	r := &openapi3.ResponseRef{}
	got := successCodes(map[string]*openapi3.ResponseRef{"404": r, "2XX": r, "204": r, "201": r, "200": r, "default": r})
	if !slices.Equal(got, []string{"200", "201", "204", "2XX"}) {
		t.Fatalf("%v", got)
	}
	if got := successCodes(nil); got != nil {
		t.Fatalf("none: %v", got)
	}
}
