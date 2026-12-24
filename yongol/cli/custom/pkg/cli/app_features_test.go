//ff:func feature=cli type=test control=sequence
//ff:what appFeatures — features 문서가 있는 app만 모으고, 하나도 없으면 nil
package cli

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestAppFeatures(t *testing.T) {
	doc := &features.Document{}
	fs := &yongol.Fullstack{Apps: map[string]*yongol.App{"shop": {Features: doc}, "admin": {}, "nil": nil}}
	if got := appFeatures(fs); len(got) != 1 || got["shop"] != doc {
		t.Errorf("features: %v", got)
	}
	if got := appFeatures(&yongol.Fullstack{Apps: map[string]*yongol.App{"admin": {}}}); got != nil {
		t.Errorf("no document: %v", got)
	}
}
