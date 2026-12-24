//ff:func feature=openapi type=test control=sequence
//ff:what errorResponses — 경로는 문서 차례, 메서드는 이름 차례로 operation마다 오류 응답을 모은다
package openapi

import "testing"

func TestErrorResponses(t *testing.T) {
	src := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /b:\n    post:\n      operationId: B\n      responses:\n        \"409\": {description: x}\n    get:\n      operationId: BList\n      responses:\n        \"200\": {description: ok}\n        default: {description: x}\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"5XX\": {description: x}\n"
	doc, _ := Parse("api.yaml", []byte(src))
	var got []string
	for _, r := range errorResponses(doc.T) {
		got = append(got, r.label)
	}
	want := []string{"the default response of BList (GET /b)", "the 409 response of B (POST /b)", "the 5XX response of A (GET /a)"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("got %q, want %q", got, want)
	}
}
