//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-001 — (OAPGV-001 진단만 세어) 열 타입마다 요구 type·format(BIGINT int64, INTEGER int32, SMALLINT 아무 format, 실수 double, DATE date, TIMESTAMPTZ date-time, UUID uuid, TEXT는 string(날짜 format 금지)·JSON 글자 array·object)만 속성 위치에 진단하고, 대조하지 않는 타입·$ref·type 없는 속성·테이블 아닌 스키마는 넘긴다
package oapg

import (
	"strings"
	"testing"
)

const columnTypeDDL = `=== dbs/main/items.sql
CREATE TABLE items (
    id BIGINT PRIMARY KEY,
    qty INTEGER NOT NULL,
    rank SMALLINT NOT NULL,
    ratio DOUBLE PRECISION NOT NULL,
    price NUMERIC(10,2) NOT NULL,
    active BOOLEAN NOT NULL,
    name TEXT NOT NULL,
    born DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    token UUID NOT NULL,
    meta JSONB NOT NULL,
    tags TEXT[] NOT NULL
);
`

func TestOapgv001ColumnType(t *testing.T) {
	cases := []struct {
		prop string
		want bool
	}{
		{"id: {type: integer, format: int64}", false},
		{"id: {type: integer}", true},
		{"id: {type: string}", true},
		{"qty: {type: integer, format: int32}", false},
		{"qty: {type: integer, format: int64}", true},
		{"rank: {type: integer}", false},
		{"ratio: {type: number, format: double}", false},
		{"ratio: {type: number}", true},
		{"price: {type: string}", false},
		{"active: {type: boolean}", false},
		{"active: {type: string}", true},
		{"name: {type: string, format: email}", false},
		{"name: {type: string, format: date-time}", true},
		{"name: {type: string, format: date}", true},
		{"name: {type: integer}", true},
		{"name: {type: array, items: {type: string}}", false},
		{"name: {type: object}", false},
		{"born: {type: string, format: date}", false},
		{"born: {type: string}", true},
		{"created_at: {type: string, format: date-time}", false},
		{"created_at: {type: [string, \"null\"], format: date-time}", false},
		{"created_at: {type: [\"null\", string]}", true},
		{"created_at: {type: string}", true},
		{"created_at: {type: string, format: date}", true},
		{"token: {type: string, format: uuid}", false},
		{"token: {type: string}", true},
		{"meta: {type: object}", false},
		{"tags: {type: array, items: {type: string}}", false},
		{"created_at: {description: any}", false},
		{"created_at: {$ref: '#/components/schemas/Other'}", false},
		{"missing: {type: integer}", false},
	}
	for _, c := range cases {
		api := "=== api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths: {}\ncomponents:\n  schemas:\n    Other: {type: string}\n    Item:\n      type: object\n      properties:\n        " + c.prop + "\n    ItemRow:\n      type: object\n      properties:\n        " + c.prop + "\n"
		got := onlyCode(checkSource(t, columnTypeDDL+api), CodeOAPGV001)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s: %v", c.prop, got)
			continue
		}
		if c.want && (got[0].Code != CodeOAPGV001 || got[0].Pos.Line != 10 || !strings.Contains(got[0].Message, "schema Item property ")) {
			t.Errorf("%s: %+v", c.prop, got[0])
		}
	}
}

func TestViewColumnType(t *testing.T) {
	source := strings.Replace(itemSource([]string{"id BIGINT PRIMARY KEY", "note TEXT NOT NULL"}, []string{"id: {type: string}", "computed: {type: string}"}), "ItemRow:", "ItemView:", 1)
	got := checkSource(t, source)
	if len(onlyCode(got, CodeOAPGV001)) != 2 || len(onlyCode(got, CodeOAPGV003)) != 1 || len(onlyCode(got, CodeOAPGL002)) != 1 {
		t.Fatal(got)
	}
}
