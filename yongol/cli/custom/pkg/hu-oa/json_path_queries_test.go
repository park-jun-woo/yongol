//ff:func feature=huoa type=test control=sequence
//ff:what jsonPathQueries — [Captures]·[Asserts]의 jsonpath 질의만 원본 순서로 모은다
package huoa

import "testing"

func TestJSONPathQueries(t *testing.T) {
	e := testRequest(t, "GET {{host}}/a\nHTTP 200\n[Captures]\nx: jsonpath \"$.a\"\ny: header \"Location\"\n[Asserts]\njsonpath \"$.b\" exists\nstatus == 200\n")
	qs := jsonPathQueries(e.Response)
	if len(qs) != 2 || qs[0].Line != 4 || qs[1].Line != 7 {
		t.Fatalf("%+v", qs)
	}
}
