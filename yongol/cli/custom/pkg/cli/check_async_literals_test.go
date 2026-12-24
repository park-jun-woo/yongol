//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncLiterals — 답과 보내는 메시지에 글자로 적은 값이 const나 형과 다르면 AATGV-003·004(안쪽 객체·배열까지), 맞는 값·맥락에서 읽은 값·형을 알 수 없는 속성은 깨끗하다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsyncLiterals(t *testing.T) {
	const (
		doc, join, say = "relay/api/asyncapi.yaml", "relay/services/room/Join.md", "relay/services/room/Say.md"
		schemas        = `components:
  schemas:
    detail:
      type: object
      properties:
        kind_name: {const: plain}
        count: {type: integer}
        rate: {type: number}
        at: {type: string, format: date-time}
        maybe: {type: [string, "null"]}
        many: {type: [string, integer]}
        any: {}
        level: {const: 1}
        part: {allOf: [{type: string}]}
`
	)
	for _, c := range []struct{ name, file, from, to, want, text string }{
		{"wrong const in the reply", join, "{room-name:", `{type: "wrong", room-name:`, "AATGV-003", `is "wrong", but the schema has const "joined"`},
		{"right const in the reply", join, "{room-name:", `{type: "joined", room-name:`, "", ""},
		{"const from the context", join, "{room-name:", `{type: 맥락["request"]["id"], room-name:`, "", ""},
		{"object for a string in the reply", join, `connection: 맥락["client"]["connection"]`, "connection: {a: 1}", "AATGV-003", "connection of message joined is object, but the schema has type string"},
		{"wrong const in a send", say, "payload: {", `payload: {type: "say", `, "AATGV-004", `has const "news"`},
		{"right const in a send", say, "payload: {", `payload: {type: "news", `, "", ""},
		{"null for a string", say, "payload: {", "payload: {note: null, ", "AATGV-004", "note of message news is null"},
		{"nested const", join, "{room-name:", `{detail: {kind-name: "x"}, room-name:`, "AATGV-003", "detail.kind-name of message joined"},
		{"string for a nested integer", join, "{room-name:", `{detail: {count: "3"}, room-name:`, "AATGV-003", `string literal "3"`},
		{"number for a nested integer", join, "{room-name:", "{detail: {count: 1.5}, room-name:", "AATGV-003", "is number"},
		{"string that is no date-time", join, "{room-name:", `{detail: {at: "yesterday"}, room-name:`, "AATGV-003", "format date-time"},
		{"array element", join, "{room-name:", `{tags: ["a", 맥락["request"]["id"], 3], room-name:`, "AATGV-003", "tags[2]"},
		{"object in an array", join, "{room-name:", "{details: [{level: 1}, {level: 2}], room-name:", "AATGV-003", "details[1].level"},
		{"allOf part", join, "{room-name:", "{detail: {part: 7}, room-name:", "AATGV-003", "detail.part"},
		{"fitting values", join, "{room-name:", `{detail: {kind-name: "plain", count: 3, rate: 1, at: "2026-12-25T00:00:00Z", maybe: null, many: true, any: 7, level: 1.0, part: "p", undeclared: 1}, tags: ["a"], room-name:`, "", ""},
		{"values of the context", join, "{room-name:", `{detail: {kind-name: 맥락["request"]["id"], count: 맥락["request"]["id"]}, tags: 맥락["request"]["id"], room-name:`, "", ""},
	} {
		edit := []string{doc, "components:\n", schemas, doc, "connection: {type: string}", "connection: {type: string}, detail: {$ref: '#/components/schemas/detail'}, details: {type: array, items: {$ref: '#/components/schemas/detail'}}, tags: {type: array, items: {type: string}}", c.file, c.from, c.to}
		ds := checkAll(yongol.ParseAll(writeTree(t, editedSpecs(t, asyncSpecs, edit))), "")
		if codesText(ds) != c.want || !strings.Contains(codesMessages(ds), c.text) {
			t.Errorf("%s: want %q with %q, got %v", c.name, c.want, c.text, ds)
		}
	}
}
