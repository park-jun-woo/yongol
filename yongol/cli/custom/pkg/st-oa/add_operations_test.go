//ff:func feature=stoa type=test control=sequence
//ff:what addOperations — operationId 있는 op를 (app, id)로, 메서드·경로·경로 항목을 함께, operationId 없는 op는 뺀다
package stoa

import "testing"

func TestAddOperations(t *testing.T) {
	in := &input{Ops: map[opKey]operation{}}
	addOperations(in, "admin", parseAPI(t, fixtureAPI+"  /ping:\n    get:\n      responses:\n        \"204\": {description: ok}\n"))
	if len(in.Ops) != 6 {
		t.Fatalf("%d ops", len(in.Ops))
	}
	o := in.Ops[opKey{App: "admin", ID: "GetPost"}]
	if o.Method != "GET" || o.Route != "/posts/{id}" || o.Item == nil || o.Op == nil || o.App != "admin" {
		t.Fatalf("%+v", o)
	}
}
