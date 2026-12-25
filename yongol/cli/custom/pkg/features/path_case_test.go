//ff:func feature=features type=test control=iteration dimension=1
//ff:what TestPathCase — 각 경로 조각의 문법과 중복 변수, 루트 경로와 OpenCLI 예외를 확인한다
package features

import "testing"

func TestPathCase(t *testing.T) {
	for _, path := range []string{"", "GET /", "GET /foo/bar", "GET /foo/foo", "GET /a/{ab}/{a}", "GET /a/{_1}", "GET /foo+bar;v=1", "GET /foo%20bar", "POST /foo/{a}/{b}", "DELETE /foo/{a}/{a}", "GET /..", "PUT /a/./b", "GET //b", "GET /a/", "GET /a/{b}/", "GET //", "GET /a//", "GET //a/", "GET /a//b/", "GET /./", "GET /a/../", "GET /{a}/{a}/", "GET a/", "GET /a/{3}", "GET /a/{b}z", "GET {a}", "get /", "GET  /a", "GET /a /b", "PATCH /a;b"} {
		want := path != "" && pathProblem(path) != ""
		if got := pathCase(path, false); got != want {
			t.Errorf("%q verdict %v, want %v", path, got, want)
		}
		if pathCase(path, true) {
			t.Errorf("OpenCLI path %q", path)
		}
	}
}
