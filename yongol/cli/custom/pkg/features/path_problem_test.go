//ff:func feature=features type=test control=iteration dimension=1
//ff:what pathProblem — 맞는 경로(끝의 / 하나 포함)는 "", 나뉘지 않음·소문자·모르는 메서드·"/" 없음·잘못된 조각·변수 중복은 까닭을 돌려준다
package features

import (
	"strings"
	"testing"
)

func TestPathProblem(t *testing.T) {
	cases := []struct{ path, want string }{
		{"POST /api/v1/posts", ""},
		{"GET /", ""},
		{"DELETE /posts/{id}/images/{imageId}", ""},
		{"PUT /a", ""},
		{"PATCH /a", ""},
		{"POST/api", "separated by one space"},
		{"post /api", "method post must be one of GET, POST, PUT, PATCH, DELETE"},
		{"HEAD /api", "method HEAD"},
		{"GET api/v1", "route must start with /"},
		{"GET /api//x", "empty segment"},
		{"GET /api/", ""},
		{"GET /a/{id}/", ""},
		{"GET //", "empty segment"},
		{"GET /api//", "empty segment"},
		{"GET //api/", "empty segment"},
		{"GET /api//x/", "empty segment"},
		{"GET /a/./", "segment . is not allowed"},
		{"GET /a/../", "segment .. is not allowed"},
		{"GET /a/{id}/b/{id}/", "path variable {id} appears twice"},
		{"GET /a/{id}/b/{id}", "path variable {id} appears twice"},
		{"GET /a/../b", "segment .. is not allowed"},
	}
	for _, c := range cases {
		got := pathProblem(c.path)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("pathProblem(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}
