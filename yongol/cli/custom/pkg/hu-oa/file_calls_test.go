//ff:func feature=huoa type=test control=sequence
//ff:what fileCalls — {{host}} 요청만 원본 순서로 맞추고 다른 주소는 뺀다
package huoa

import "testing"

func TestFileCalls(t *testing.T) {
	ops := testOps(t)
	f := parseHurl(t, "tests/a.hurl", "GET {{base}}/posts\nHTTP 200\nPOST {{host}}/posts?x=1\nHTTP 201\nGET {{host}}/nope\nHTTP 200\n")
	got := fileCalls(f, ops)
	if len(got) != 2 || got[0].File != "tests/a.hurl" || got[0].Path != "/posts" || got[0].Op.ID != "CreatePost" || got[1].Route != nil {
		t.Fatalf("%+v", got)
	}
}
