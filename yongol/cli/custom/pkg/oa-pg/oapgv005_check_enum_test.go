//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-005 — CHECK IN 열의 속성에 enum이 없거나 값 모음이 다르면 진단하고, 순서·null 값만 다른 enum, CHECK 없는 열, $ref 속성, 요청 본문이 $ref로 받지 않는 스키마은 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgv005CheckEnum(t *testing.T) {
	cols := []string{"id BIGINT PRIMARY KEY", "status TEXT NOT NULL CHECK (status IN ('open', 'closed'))", "level INTEGER NOT NULL", "CHECK (level IN (1, 2))"}
	cases := []struct {
		prop string
		want bool
	}{
		{"status: {type: string}", true},
		{"status: {type: string, enum: [open]}", true},
		{"status: {type: string, enum: [open, closed, gone]}", true},
		{"status: {type: string, enum: [closed, open]}", false},
		{"status: {type: [string, \"null\"], enum: [open, closed, null]}", false},
		{"status: {$ref: '#/components/schemas/ItemRow'}", false},
		{"level: {type: integer, enum: [2, 1]}", false},
		{"level: {type: integer}", true},
		{"id: {type: integer, format: int64}", false},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, itemSource(cols, []string{c.prop})), CodeOAPGV005)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s: %v", c.prop, got)
		}
	}
	response := strings.Replace(itemSource(cols, []string{"status: {type: string}"}), "schemas/Item'", "schemas/ItemRow'", 1)
	if got := onlyCode(checkSource(t, response), CodeOAPGV005); len(got) != 0 {
		t.Errorf("schema no request body takes: %v", got)
	}
}
