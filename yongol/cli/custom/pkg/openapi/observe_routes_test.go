//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what observeRoutes — 바른 관측 목록은 진단이 없고, 빈 값·틀린 항목·겹침·paths와의 충돌은 항목마다 키 자리에 OAV-002
package openapi

import (
	"slices"
	"strings"
	"testing"
)

func TestObserveRoutes(t *testing.T) {
	const ok = "{method: GET, path: /, kind: http, auth: session}"
	doc := pathDoc("GET /users/{id}", "GET /files/{name}.json", "GET /health")
	for _, c := range []struct {
		value string
		want  []string // a part of each message, in order
	}{
		{"[" + ok + "]", nil},
		{"[" + ok + ", {method: POST, path: /, kind: http, auth: public}, {method: GET, path: /ws, kind: wss, auth: bearer}]", nil},
		{"[{method: HEAD, path: /login, kind: http, auth: public}, {method: HEAD, path: /login/, kind: http, auth: public}]", nil},
		{"[{method: GET, path: /health/, kind: http, auth: public}, {method: GET, path: /users/, kind: http, auth: public}, {method: GET, path: /users/7/, kind: http, auth: public}]", nil},
		{"", []string{"at least one route"}},
		{"null", []string{"at least one route"}},
		{"[]", []string{"at least one route"}},
		{ok, []string{"at least one route"}},
		{"[null, " + ok + "]", []string{"[0] must be a mapping"}},
		{"[" + ok + ", " + ok + "]", []string{"[1] repeats GET / of item 0"}},
		{"[{method: DELETE, path: /health, kind: http, auth: public}]", []string{"[0] path /health falls on the path /health"}},
		{"[{method: GET, path: /users/me, kind: http, auth: public}]", []string{"falls on the path /users/{id}"}},
		{"[{method: GET, path: /files/a.json, kind: http, auth: public}]", []string{"falls on the path /files/{name}.json"}},
		{"[{method: get, path: /, kind: http, auth: public}, {method: GET, path: /a//b, kind: http, auth: public}]", []string{"[0] method must be", "[1] path /a//b"}},
	} {
		_, ds := Parse("api.yaml", []byte("x-yongol-observe: "+c.value+"\n"+doc))
		if len(ds) != len(c.want) {
			t.Errorf("%s: got %v, want %q", c.value, ds, c.want)
			continue
		}
		for i, d := range ds {
			if d.Code != CodeUnknownExtension || d.Line != 1 || d.Col != 1 || !strings.Contains(d.Message, c.want[i]) {
				t.Errorf("%s: got %v, want %q at 1:1", c.value, d, c.want[i])
			}
		}
	}
	misplaced := strings.Replace(doc, "      operationId: Op1", "      operationId: Op1\n      x-yongol-observe: ["+ok+"]", 1)
	if got := codeLines(misplaced, CodeUnknownExtension); !slices.Equal(got, []string{"7:7 OAV-002"}) {
		t.Errorf("on an operation: got %v", got)
	}
}
