//ff:func feature=openapi type=test control=sequence
//ff:what pathKeys — 경로 키를 문서에 나온 차례로, 경로가 없으면 nil
package openapi

import (
	"slices"
	"testing"
)

func TestPathKeys(t *testing.T) {
	doc, _ := Parse("api.yaml", []byte(pathDoc("GET /z", "GET /a/{id}", "GET /m")))
	if got := pathKeys(doc.T); !slices.Equal(got, []string{"/z", "/a/{id}", "/m"}) {
		t.Errorf("got %v", got)
	}
	if got := pathKeys(nil); got != nil {
		t.Errorf("nil doc: %v", got)
	}
}
