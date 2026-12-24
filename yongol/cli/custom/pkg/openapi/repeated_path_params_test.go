//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what repeatedPathParams — 한 경로에 같은 {이름}이 두 번이면 경로 키에 OAV-003 하나, 이름이 다르면 없음
package openapi

import (
	"slices"
	"testing"
)

func TestRepeatedPathParams(t *testing.T) {
	for src, want := range map[string][]string{
		"openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a/{id}/b/{id}:\n    get:\n      operationId: A\n      parameters:\n        - {name: id, in: path, required: true, schema: {type: string}}\n      responses:\n        \"200\": {description: ok}\n": {"4:3 OAV-003"},
		"openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a/{aid}/b/{bid}:\n    get:\n      operationId: A\n      parameters:\n        - {name: aid, in: path, required: true, schema: {type: string}}\n        - {name: bid, in: path, required: true, schema: {type: string}}\n      responses:\n        \"200\": {description: ok}\n": {},
	} {
		if got := codeLines(src, CodePathParamRepeat); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v\n%s", got, want, src)
		}
	}
}
