//ff:func feature=stoa type=test control=sequence
//ff:what mediaSchema — application/json, 다음 multipart/form-data, 다음 이름 순 첫 내용 유형, 스키마 없으면 nil
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestMediaSchema(t *testing.T) {
	j, m, x := openapi3.NewStringSchema(), openapi3.NewIntegerSchema(), openapi3.NewBoolSchema()
	media := func(s *openapi3.Schema) *openapi3.MediaType { return openapi3.NewMediaType().WithSchema(s) }
	all := openapi3.Content{"text/plain": media(x), "multipart/form-data": media(m), "application/json": media(j)}
	if got := mediaSchema(all); got != j {
		t.Fatalf("json: %v", got)
	}
	delete(all, "application/json")
	if got := mediaSchema(all); got != m {
		t.Fatalf("multipart: %v", got)
	}
	if got := mediaSchema(openapi3.Content{"text/plain": media(x), "application/xml": {}}); got != x {
		t.Fatalf("first with schema: %v", got)
	}
	if got := mediaSchema(nil); got != nil {
		t.Fatalf("none: %v", got)
	}
}
