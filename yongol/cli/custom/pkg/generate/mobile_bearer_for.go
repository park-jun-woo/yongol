//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what mobileBearerFor — operation의 실효 보안이 Bearer 토큰을 요구하는지. 실효 보안 목록이 비었을 때만 공개(거짓)이고 빈 요구({})는 공개로 보지 않는다. Bearer 하나로 통과할 대안이 없으면 오류
package generate

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileBearerFor reports whether op of t asks for a bearer token. Its
// security is a list of alternatives: one that a bearer token satisfies
// alone is enough. Only an empty list is public. An empty requirement ({})
// opens nothing: the generated server asks for a credential whenever the
// list is not empty. A server in the auth mode cookie reads no token from
// the Authorization header, only API keys.
func mobileBearerFor(t *openapi3.T, op *openapi3.Operation, mode string, pos diagnostic.Pos) (bool, error) {
	sec := t.Security
	if op.Security != nil {
		sec = *op.Security
	}
	if len(sec) == 0 {
		return false, nil
	}
	if mode == "cookie" && len(openapi.BearerKeys(t, op)) == 0 {
		return false, mobileRefused(pos, "%s needs a signed-in user, but backend.auth.mode is cookie and the server takes no bearer token", op.OperationID)
	}
	for _, req := range sec {
		if t.Components != nil && mobileBearerAlone(t.Components.SecuritySchemes, req) {
			return true, nil
		}
	}
	return false, mobileRefused(pos, "%s has no security alternative of a bearer token alone; other schemes are not supported", op.OperationID)
}
