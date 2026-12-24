//ff:func feature=cli type=util control=iteration dimension=2
//ff:what keyOps — app에서 API 키를 받는 op(키 스킴을 선언한 OpenAPI operation, httpApiKey 서버의 receive). backend.auth.api_key가 없으면 비었다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// keyOps returns the names of the operations of app that take API keys.
func keyOps(app *yongol.App, m *manifest.Manifest) map[string]bool {
	out := map[string]bool{}
	if m.APIKeys() == nil {
		return out
	}
	if a := app.AsyncAPI; a != nil && a.IsServer() && a.TakesKeys() {
		for _, o := range a.Receives() {
			out[o.Key] = true
		}
	}
	if app.OpenAPI == nil || app.OpenAPI.T == nil || app.OpenAPI.T.Paths == nil {
		return out
	}
	for _, item := range app.OpenAPI.T.Paths.Map() {
		for _, op := range item.Operations() {
			if len(openapi.KeyUseOf(app.OpenAPI.T, op).Headers) > 0 {
				out[op.OperationID] = true
			}
		}
	}
	return out
}
