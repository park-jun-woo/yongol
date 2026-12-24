//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what appOperations — 경로 순, 같은 경로 안에서 메서드 순으로 펼치고 app을 붙인다
package huoa

import "testing"

func TestAppOperations(t *testing.T) {
	got := appOperations("admin", parseAPI(t, testAPI))
	var seen []string
	for _, o := range got {
		if o.App != "admin" || o.Op == nil || o.Protected {
			t.Fatalf("%+v", o)
		}
		seen = append(seen, o.Method+" "+o.Route+" "+o.ID)
	}
	want := "[GET /posts ListPosts POST /posts CreatePost GET /posts/latest LatestPost GET /posts/{id} GetPost]"
	if s := sprint(seen); s != want {
		t.Fatalf("got %s", s)
	}
}
