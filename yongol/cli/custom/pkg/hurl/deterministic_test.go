//ff:func feature=hurl type=test control=sequence
//ff:what 결정성 — 같은 폴더를 두 번 파싱하면 결과·진단이 바이트까지 같고, 파일은 경로 순·항목은 원문 순
package hurl

import (
	"encoding/json"
	"testing"
)

func TestDeterministic(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"b.hurl":         "GET http://b/2\nHTTP 200\n\nGET http://b/1\nHTTP 201\n",
		"a.hurl":         "GET http://a/{{x y}}\nHTTP 200\n[Asserts]\n",
		"sub/c.HURL":     "DELETE http://c\n",
		"sub/empty.hurl": "# nothing here\n",
		"notes.txt":      "GET http://ignored\n",
		"z.hurl":         "GET http://z\nHTTP 2xx\n",
	}
	writeTree(t, dir, files)
	first, d1 := ParseDir(dir)
	second, d2 := ParseDir(dir)
	j1, _ := json.Marshal([]any{first, d1})
	j2, _ := json.Marshal([]any{second, d2})
	if string(j1) != string(j2) {
		t.Fatalf("two runs differ:\n%s\n%s", j1, j2)
	}
	if got := fmtJSON(relPaths(dir, first)); got != `["a.hurl","b.hurl","sub/c.HURL","sub/empty.hurl","z.hurl"]` {
		t.Errorf("file order: %s", got)
	}
	if b := first[1]; len(b.Entries) != 2 || b.Entries[0].Request.URL.String() != "http://b/2" || b.Entries[1].Request.URL.String() != "http://b/1" {
		t.Errorf("entries must keep source order: %+v", b.Entries)
	}
	if len(first[3].Entries) != 0 || len(first[4].Entries) != 0 {
		t.Errorf("files with no entries, and failed files, must be kept with no entries")
	}
	if len(d1) != 2 || d1[0].Code != CodeIgnoredInput || d1[1].Code != "HUP-002" {
		t.Errorf("diagnostics: %v", d1)
	}
}
