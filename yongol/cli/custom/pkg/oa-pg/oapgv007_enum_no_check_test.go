//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-007 — enum을 적은 속성의 열에 CHECK IN이 없으면 진단하고, CHECK IN 열·enum 없는 속성·null만 있는 enum, 요청 본문이 $ref로 받지 않는 스키마은 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgv007EnumNoCheck(t *testing.T) {
	cols := []string{"id BIGINT PRIMARY KEY", "status TEXT NOT NULL CHECK (status IN ('open', 'closed'))", "kind TEXT NOT NULL"}
	cases := []struct {
		prop string
		want bool
	}{
		{"kind: {type: string, enum: [a, b]}", true},
		{"kind: {type: string}", false},
		{"kind: {type: [string, \"null\"], enum: [null]}", false},
		{"status: {type: string, enum: [open, closed]}", false},
		{"other: {type: string, enum: [a]}", false},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, itemSource(cols, []string{c.prop})), CodeOAPGV007)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s: %v", c.prop, got)
		}
	}
	response := strings.Replace(itemSource(cols, []string{"kind: {type: string, enum: [a, b]}"}), "schemas/Item'", "schemas/ItemRow'", 1)
	if got := onlyCode(checkSource(t, response), CodeOAPGV007); len(got) != 0 {
		t.Errorf("schema no request body takes: %v", got)
	}
}
