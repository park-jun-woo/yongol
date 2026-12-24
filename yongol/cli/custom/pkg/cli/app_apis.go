//ff:func feature=cli type=util control=iteration dimension=1
//ff:what appAPIs — ParseAll이 읽은 app별 OpenAPI 문서(app 이름 → 문서). 문서가 하나도 없으면 nil
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// appAPIs maps every app that has an OpenAPI document to it, as
// openapi.CheckApps wants them. A project with no document gives nil.
func appAPIs(fs *yongol.Fullstack) map[string]*openapi.Document {
	var out map[string]*openapi.Document
	for name, a := range fs.Apps {
		if a == nil || a.OpenAPI == nil {
			continue
		}
		if out == nil {
			out = map[string]*openapi.Document{}
		}
		out[name] = a.OpenAPI
	}
	return out
}
