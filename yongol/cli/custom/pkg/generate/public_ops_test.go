//ff:func feature=generate type=test control=sequence
//ff:what publicOps 시험 — 문서 보안을 물려받은 op는 빼고, security: []인 op를 정렬해서
package generate

import (
	"slices"
	"testing"
)

func TestPublicOps(t *testing.T) {
	if got := publicOps(loadOpenAPI(t, securedOpenAPI)); !slices.Equal(got, []string{"Health", "Login"}) {
		t.Errorf("got %v", got)
	}
	open := loadOpenAPI(t, "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"204\": {description: ok}\n")
	if got := publicOps(open); !slices.Equal(got, []string{"A"}) {
		t.Errorf("no security: got %v", got)
	}
}
