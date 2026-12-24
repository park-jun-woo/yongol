//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what errorBodyMissing — 본문 없는 4xx·5xx·NXX·default 응답은 응답 자리에 OAV-006($ref 응답은 쓰는 자리), 2xx·JSON 스키마 있는 응답은 통과
package openapi

import (
	"slices"
	"testing"
)

func TestErrorBodyMissing(t *testing.T) {
	head := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"204\": {description: ok}\n"
	body := "          content:\n            application/json:\n              schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}\n"
	for name, c := range map[string]struct {
		src  string
		want []string
	}{
		"exact":     {head + "        \"404\": {description: x}\n", []string{"9:9 OAV-006"}},
		"range":     {head + "        \"5XX\": {description: x}\n", []string{"9:9 OAV-006"}},
		"default":   {head + "        default: {description: x}\n", []string{"9:9 OAV-006"}},
		"no schema": {head + "        \"409\":\n          description: x\n          content:\n            application/json: {}\n", []string{"9:9 OAV-006"}},
		"other":     {head + "        \"409\":\n          description: x\n          content:\n            text/plain: {schema: {type: string}}\n", []string{"9:9 OAV-006"}},
		"ref":       {head + "        \"404\": {$ref: '#/components/responses/E'}\ncomponents:\n  responses:\n    E: {description: x}\n", []string{"9:9 OAV-006"}},
		"json":      {head + "        \"404\":\n          description: x\n" + body, []string{}},
		"success":   {head + "        \"302\": {description: moved}\n", []string{}},
	} {
		if got := codeLines(c.src, CodeErrorBodyMissing); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v\n%s", name, got, c.want, c.src)
		}
	}
}
