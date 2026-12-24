//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-006 — 한 엔티티를 돌려주는 성공 응답의 모양이 둘 이상이면 엔티티마다 하나를 ID 첫 operation의 operationId에 진단하고, 한 모양·엔티티 아닌 응답(키 하나, 열 아닌 키, 배열, 테이블 아닌 $ref)은 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgv006DivergentResponse(t *testing.T) {
	const ref = "{$ref: '#/components/schemas/Item'}"
	cases := []struct {
		schemas []string
		want    bool
	}{
		{[]string{ref, ref}, false},
		{[]string{ref, "{type: object, properties: {id: {type: integer}, name: {type: string}}}"}, true},
		{[]string{"{type: object, properties: {id: {type: integer}, name: {type: string}}}", "{type: object, properties: {id: {type: integer}, note: {type: string}}}"}, true},
		{[]string{ref, "{type: object, properties: {id: {type: integer}}}"}, false},
		{[]string{ref, "{type: object, properties: {id: {type: integer}, extra: {type: string}}}"}, false},
		{[]string{ref, "{type: array, items: " + ref + "}"}, false},
		{[]string{ref, "{$ref: '#/components/schemas/Tag'}"}, false},
		{[]string{ref, "{type: object, properties: {id: {type: integer}, label: {type: string}}}"}, false},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, responsesSource(c.schemas...)), CodeOAPGV006)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%v: %v", c.schemas, got)
			continue
		}
		if c.want && (!strings.Contains(got[0].Message, "Op1 = ") || !strings.Contains(got[0].Message, "Op2 = inline {id, ") || got[0].Pos.Line != 6) {
			t.Errorf("%v: %+v", c.schemas, got[0])
		}
	}
}
