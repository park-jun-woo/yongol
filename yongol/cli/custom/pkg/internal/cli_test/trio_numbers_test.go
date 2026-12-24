//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioNumbers — 스키마가 안을 정하지 않은 값의 수도 업무의 규칙에서 같은 값이면 같다: 1과 1.0, 1e0은 규칙에 걸리고 2와 int64를 넘는 수는 지나간다
package cli_test

import (
	"slices"
	"strings"
	"testing"
)

func TestTrioNumbers(t *testing.T) {
	specs := trioTree(t, slices.Concat(trioVariants["messages only"], []string{
		"hub/api/asyncapi.yaml", "room_name: {type: string}", "room_name: {type: string}, keys: {type: array}",
		"hub/services/room/Join.md", `{value: 맥락["request"]["room-name"], target: "closed"} 를 기준으로 하는 ~expression~.~NotEquals~`, `{value: 1, list: 맥락["request"]["keys"]} 를 기준으로 하는 ~expression~.~IsNotIn~`,
	})...)
	s := startSpecs(t, specs, true, "./cmd", nil, nil)
	const refused, joined = "Room is closed", `"type":"joined"`
	for n, want := range map[string]string{"1": refused, "1.0": refused, "1e0": refused, "2": joined, "18446744073709551616": joined} {
		p, status, err := trioDial(t, s.ws, nil, "")
		if p == nil {
			t.Fatalf("status %d, %v", status, err)
		}
		p.send(t, wsText, `{"type":"join","id":"j-1","room_name":"lobby","keys":[`+n+`]}`)
		if _, got := p.next(t); !strings.Contains(string(got), want) {
			t.Errorf("%s: %q, want %s", n, got, want)
		}
	}
}
