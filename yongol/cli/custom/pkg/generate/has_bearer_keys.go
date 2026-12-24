//ff:func feature=generate type=util control=iteration dimension=3
//ff:what hasBearerKeys — app의 OpenAPI 가운데 API 키를 Bearer로 받는 op이 있는지
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// hasBearerKeys reports whether an operation of fs takes API keys as bearer
// tokens: then the package internal/apikey is generated.
func hasBearerKeys(fs *yongol.Fullstack) bool {
	for _, app := range fs.Apps {
		if app.OpenAPI == nil || app.OpenAPI.T == nil || app.OpenAPI.T.Paths == nil {
			continue
		}
		for _, item := range app.OpenAPI.T.Paths.Map() {
			for _, op := range item.Operations() {
				if len(openapi.BearerKeys(app.OpenAPI.T, op)) > 0 {
					return true
				}
			}
		}
	}
	return false
}
