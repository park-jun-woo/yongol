//ff:func feature=huoa type=test control=sequence
//ff:what jsonSchema — application/json 스키마, 미디어 형식이나 스키마가 없으면 nil
package huoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestJSONSchema(t *testing.T) {
	s := &openapi3.Schema{}
	if got := jsonSchema(openapi3.NewContentWithJSONSchema(s)); got != s {
		t.Fatal("json")
	}
	if jsonSchema(openapi3.Content{"text/plain": openapi3.NewMediaType()}) != nil || jsonSchema(openapi3.Content{"application/json": openapi3.NewMediaType()}) != nil {
		t.Fatal("no json schema")
	}
}
