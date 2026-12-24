//ff:func feature=huoa type=test control=sequence
//ff:what jsonPathOnly — jsonpath 종류만 순서대로 남긴다
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestJSONPathOnly(t *testing.T) {
	got := jsonPathOnly([]hurl.Query{{Type: "header"}, {Type: "jsonpath"}, {Type: "status"}})
	if len(got) != 1 || got[0].Type != "jsonpath" {
		t.Fatalf("%+v", got)
	}
}
