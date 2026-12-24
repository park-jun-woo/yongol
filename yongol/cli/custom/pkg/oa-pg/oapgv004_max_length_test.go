//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-004 — VARCHAR(n)·CHAR(n) 열의 string 속성에 maxLength가 없거나 n보다 크면 진단하고, n 이하·TEXT·배열 열·string 아닌 속성, 요청 본문이 $ref로 받지 않는 스키마은 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgv004MaxLength(t *testing.T) {
	cols := []string{"id BIGINT PRIMARY KEY", "name VARCHAR(50) NOT NULL", "code CHAR(3) NOT NULL", "body TEXT NOT NULL", "tags VARCHAR(10)[] NOT NULL"}
	cases := []struct {
		prop string
		want bool
	}{
		{"name: {type: string}", true},
		{"name: {type: string, maxLength: 51}", true},
		{"name: {type: string, maxLength: 50}", false},
		{"name: {type: string, maxLength: 20}", false},
		{"name: {type: [string, \"null\"]}", true},
		{"code: {type: string}", true},
		{"code: {type: string, maxLength: 3}", false},
		{"body: {type: string}", false},
		{"tags: {type: array, items: {type: string}}", false},
		{"name: {description: any}", false},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, itemSource(cols, []string{c.prop})), CodeOAPGV004)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s: %v", c.prop, got)
		}
	}
	response := strings.Replace(itemSource(cols, []string{"name: {type: string}"}), "schemas/Item'", "schemas/ItemRow'", 1)
	if got := onlyCode(checkSource(t, response), CodeOAPGV004); len(got) != 0 {
		t.Errorf("schema no request body takes: %v", got)
	}
}
