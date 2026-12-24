//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGL-001 — 모양이 하나인 엔티티의 인라인 성공 응답마다 operationId에 알리고, $ref 응답과 모양이 갈린 엔티티(OAPGV-006 몫)는 넘긴다
package oapg

import "testing"

func TestOapgl001InlineResponse(t *testing.T) {
	const ref = "{$ref: '#/components/schemas/Item'}"
	const inline = "{type: object, properties: {id: {type: integer}, name: {type: string}}}"
	cases := []struct {
		schemas []string
		want    int
	}{
		{[]string{ref}, 0},
		{[]string{inline}, 1},
		{[]string{inline, inline}, 2},
		{[]string{ref, inline}, 0},
		{[]string{"{type: object, properties: {id: {type: integer}, label: {type: string}}}", ref}, 1},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, responsesSource(c.schemas...)), CodeOAPGL001)
		if len(got) != c.want {
			t.Errorf("%v: %v", c.schemas, got)
		}
	}
}
