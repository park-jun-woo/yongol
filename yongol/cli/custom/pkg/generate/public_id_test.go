//ff:func feature=generate type=test control=sequence
//ff:what publicID 시험 — 빈 보안은 공개, 요구가 있으면 없음
package generate

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestPublicID(t *testing.T) {
	if got := publicID("Login", nil); !slices.Equal(got, []string{"Login"}) {
		t.Errorf("got %v", got)
	}
	if got := publicID("GetMe", openapi3.SecurityRequirements{{"bearerAuth": {}}}); got != nil {
		t.Errorf("got %v", got)
	}
}
