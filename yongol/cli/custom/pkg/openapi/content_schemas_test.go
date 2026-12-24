//ff:func feature=openapi type=test control=sequence
//ff:what contentSchemas — 미디어 타입 이름 차례로, 스키마 없는 미디어 타입은 뺀다
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestContentSchemas(t *testing.T) {
	a, b := openapi3.NewStringSchema().NewRef(), openapi3.NewObjectSchema().NewRef()
	c := openapi3.Content{"text/plain": {Schema: b}, "application/json": {Schema: a}, "image/png": {}}
	if got := contentSchemas(c); len(got) != 2 || got[0] != a || got[1] != b {
		t.Errorf("got %v", got)
	}
}
