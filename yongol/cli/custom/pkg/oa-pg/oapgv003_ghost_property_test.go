//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-003 — 테이블 이름 스키마의 속성 가운데 열이 아닌 것($ref 속성 포함)만 진단하고, 테이블 아닌 스키마는 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgv003GhostProperty(t *testing.T) {
	cols := []string{"id BIGINT PRIMARY KEY", "name TEXT NOT NULL"}
	cases := []struct {
		prop string
		want bool
	}{
		{"name: {type: string}", false},
		{"nickname: {type: string}", true},
		{"owner: {$ref: '#/components/schemas/ItemRow'}", true},
	}
	for _, c := range cases {
		got := onlyCode(checkSource(t, itemSource(cols, []string{"id: {type: integer, format: int64}", c.prop})), CodeOAPGV003)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s: %v", c.prop, got)
			continue
		}
		if c.want && !strings.Contains(got[0].Message, "schema Item property ") {
			t.Errorf("%s: %+v", c.prop, got[0])
		}
	}
}
