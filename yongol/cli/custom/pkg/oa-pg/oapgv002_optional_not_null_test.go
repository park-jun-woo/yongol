//ff:func feature=oapg type=test control=iteration dimension=1
//ff:what OAPGV-002 — 요청 본문이 테이블 이름 스키마의 $ref일 때 required·readOnly 아닌 속성의 열이 NOT NULL·DEFAULT 없음이면 속성 위치에 진단하고, @nullable·DEFAULT·serial·identity 열, 인라인 본문, 테이블 아닌 스키마는 넘긴다
package oapg

import (
	"strings"
	"testing"
)

const optionalDDL = `=== dbs/main/items.sql
CREATE TABLE items (
    id BIGSERIAL PRIMARY KEY,
    seq BIGINT NOT NULL GENERATED ALWAYS AS IDENTITY,
    name TEXT NOT NULL,
    note TEXT, -- @nullable
    qty INTEGER NOT NULL DEFAULT 0
);
`

func TestOapgv002OptionalNotNull(t *testing.T) {
	cases := []struct {
		body, extra string
		want        bool
	}{
		{"{$ref: '#/components/schemas/Item'}", "", true},
		{"{$ref: '#/components/schemas/Item'}", "      required: [name]\n", false},
		{"{$ref: '#/components/schemas/ItemInput'}", "", false},
		{"{type: object, properties: {name: {type: string}}}", "", false},
	}
	for _, c := range cases {
		api := "=== api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /items:\n    post:\n      operationId: CreateItem\n      requestBody:\n        content:\n          application/json:\n            schema: " + c.body + "\n      responses:\n        \"204\": {description: ok}\ncomponents:\n  schemas:\n    ItemInput:\n      type: object\n      properties:\n        name: {type: string}\n    Item:\n      type: object\n" + c.extra + "      properties:\n        id: {type: integer, format: int64}\n        seq: {type: integer, format: int64}\n        name: {type: string}\n        note: {type: string}\n        qty: {type: integer, format: int32}\n"
		got := onlyCode(checkSource(t, optionalDDL+api), CodeOAPGV002)
		if len(got) != map[bool]int{true: 1}[c.want] {
			t.Errorf("%s %q: %v", c.body, c.extra, got)
			continue
		}
		if c.want && (!strings.Contains(got[0].Message, "CreateItem") || !strings.Contains(got[0].Message, "items.name") || got[0].Pos.Line != 24) {
			t.Errorf("%s: %+v", c.body, got[0])
		}
	}
	readOnly := optionalDDL + "=== api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /items:\n    post:\n      operationId: CreateItem\n      requestBody:\n        content:\n          application/json:\n            schema: {$ref: '#/components/schemas/Item'}\n      responses:\n        \"204\": {description: ok}\ncomponents:\n  schemas:\n    Item:\n      type: object\n      properties:\n        name: {type: string, readOnly: true}\n"
	if got := onlyCode(checkSource(t, readOnly), CodeOAPGV002); len(got) != 0 {
		t.Errorf("readOnly: %v", got)
	}
}
