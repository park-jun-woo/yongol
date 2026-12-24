//ff:func feature=openapi type=test control=sequence
//ff:what pathParamNames — 경로 키의 {이름}을 차례대로, 겹침도 그대로
package openapi

import (
	"slices"
	"testing"
)

func TestPathParamNames(t *testing.T) {
	if got := pathParamNames("/a/{id}/b/{id}/{name}.json"); !slices.Equal(got, []string{"id", "id", "name"}) {
		t.Errorf("got %v", got)
	}
	if got := pathParamNames("/a/b"); got != nil {
		t.Errorf("no params: %v", got)
	}
}
