//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what errorBodyFields — 오류 본문 스키마의 code·error가 없거나 string이 아니거나 required가 아니면 OAV-007(공유 스키마는 필드마다 한 번), 본문 없는 응답·2xx·allOf로 갖춘 것은 통과
package openapi

import (
	"slices"
	"testing"
)

func TestErrorBodyFields(t *testing.T) {
	head := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {$ref: '#/components/schemas/E'}\n        \"404\":\n          description: x\n          content:\n            application/json:\n              schema: {$ref: '#/components/schemas/E'}\n        \"500\":\n          description: x\n          content:\n            application/json:\n              schema: {$ref: '#/components/schemas/E'}\ncomponents:\n  schemas:\n    E:\n"
	for name, c := range map[string]struct {
		schema string
		want   []string
	}{
		"missing both": {"      type: object\n      properties:\n        message: {type: string}\n", []string{"25:5 OAV-007", "25:5 OAV-007"}},
		"not required": {"      type: object\n      required: [error]\n      properties:\n        code: {type: string}\n        error: {type: string}\n", []string{"29:9 OAV-007"}},
		"not string":   {"      type: object\n      required: [code, error]\n      properties:\n        code: {type: integer}\n        error: {type: string}\n", []string{"29:9 OAV-007"}},
		"ok":           {"      type: object\n      required: [code, error]\n      properties:\n        code: {type: string}\n        error: {type: string}\n        details: {type: object}\n", []string{}},
		"allOf":        {"      allOf:\n        - {type: object, required: [code], properties: {code: {type: string}}}\n        - {type: object, required: [error], properties: {error: {type: string}}}\n", []string{}},
	} {
		if got := codeLines(head+c.schema, CodeErrorBodyFields); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
	if got := codeLines("openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"404\": {description: x}\n", CodeErrorBodyFields); len(got) != 0 {
		t.Errorf("no body: %v", got)
	}
}
