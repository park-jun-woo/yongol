//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what walkSchema — 닿지 못한 첫 단계 번호, 다 닿거나 열린 스키마에서 멈추면 -1
package huoa

import "testing"

func TestWalkSchema(t *testing.T) {
	s := responseSchema(call{Op: &testOps(t)[0], Entry: testRequest(t, "GET {{host}}/posts\nHTTP 200\n")})
	for p, want := range map[string]int{
		"$.items[0].id":   -1,
		"$.items[0].x":    2,
		"$.items.id":      1,
		"$.meta.any.deep": -1,
		"$.nope":          0,
		"$":               -1,
	} {
		steps, _ := jsonPathSteps(p)
		if got := walkSchema(s, steps); got != want {
			t.Errorf("%s: %d", p, got)
		}
	}
}
