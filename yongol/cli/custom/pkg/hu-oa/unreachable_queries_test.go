//ff:func feature=huoa type=test control=sequence
//ff:what unreachableQueries — 닿지 않는 질의마다 하나, 자리표시자·"$" 밖 경로·닿는 경로는 건너뛴다
package huoa

import "testing"

func TestUnreachableQueries(t *testing.T) {
	ops := testOps(t)
	c := call{Op: &ops[0], Entry: testRequest(t, "GET {{host}}/posts\nHTTP 200\n[Asserts]\njsonpath \"$.x\" exists\njsonpath \"$.{{k}}\" exists\njsonpath \"x\" exists\njsonpath \"$.meta\" exists\n")}
	got := unreachableQueries(jsonPathQueries(c.Entry.Response), responseSchema(c), c)
	if len(got) != 1 || got[0].Pos.Line != 4 {
		t.Fatalf("%+v", got)
	}
}
