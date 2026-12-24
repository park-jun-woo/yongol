//ff:func feature=cli type=test control=sequence
//ff:what appAPIs — OpenAPI 문서가 있는 app만 모으고, 하나도 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestAppAPIs(t *testing.T) {
	doc := &openapi.Document{}
	fs := &yongol.Fullstack{Apps: map[string]*yongol.App{"shop": {OpenAPI: doc}, "admin": {}, "nil": nil}}
	if got := appAPIs(fs); len(got) != 1 || got["shop"] != doc {
		t.Errorf("apis: %v", got)
	}
	if got := appAPIs(&yongol.Fullstack{Apps: map[string]*yongol.App{"admin": {}}}); got != nil {
		t.Errorf("no document: %v", got)
	}
}
