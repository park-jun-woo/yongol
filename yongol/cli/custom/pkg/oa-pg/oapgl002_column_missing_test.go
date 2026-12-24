//ff:func feature=oapg type=test control=sequence
//ff:what OAPGL-002 — 테이블 이름 스키마에 없는 열마다 스키마 위치에 알리고, @sensitive·@archived 열과 테이블 아닌 스키마는 넘긴다
package oapg

import (
	"strings"
	"testing"
)

func TestOapgl002ColumnMissing(t *testing.T) {
	cols := []string{"id BIGINT PRIMARY KEY", "name TEXT NOT NULL", "note TEXT NOT NULL", "password_hash TEXT NOT NULL, -- @sensitive\n    old TEXT NOT NULL /* @archived */"}
	got := onlyCode(checkSource(t, itemSource(cols, []string{"id: {type: integer, format: int64}"})), CodeOAPGL002)
	if len(got) != 2 || !strings.Contains(got[0].Message, "items.name") || !strings.Contains(got[1].Message, "items.note") || got[0].Pos.Line != 5 {
		t.Errorf("got %v", got)
	}
}
