//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what reader.bundle — 스키마가 든 자리의 $ref만 바꾸고, 이름이 $ref인 속성과 데이터 속의 $ref는 그대로 둔다
package asyncapi

import (
	"testing"
)

func TestBundle(t *testing.T) {
	const components = "\ncomponents: {schemas: {a: {type: string}, b: {$ref: '#/components/schemas/a'}}}\n"
	for src, want := range map[string]string{
		"{type: object}": `{"type":"object"}`,
		"{type: object, properties: {x: {$ref: '#/components/schemas/b'}}}":              `{"definitions":{"a":{"type":"string"},"b":{"$ref":"#/definitions/a"}},"properties":{"x":{"$ref":"#/definitions/b"}},"type":"object"}`,
		"{properties: {$ref: {const: {$ref: '#/components/schemas/a'}}}}":                `{"properties":{"$ref":{"const":{"$ref":"#/components/schemas/a"}}}}`,
		"{dependencies: {x: [y], z: {items: [{$ref: '#/components/schemas/a'}, true]}}}": `{"definitions":{"a":{"type":"string"}},"dependencies":{"x":["y"],"z":{"items":[{"$ref":"#/definitions/a"},true]}}}`,
		"{additionalProperties: false, description: <b>, maximum: 12345678901234567890}": `{"additionalProperties":false,"description":"<b>","maximum":12345678901234567890}`,
	} {
		r := &reader{data: []byte("schema: " + src + components)}
		r.readYAML()
		if got := string(r.bundle(find(r.root, "schema").val)); got != want || len(r.diags) != 0 {
			t.Errorf("%s\n got %s\nwant %s (%v)", src, got, want, r.diags)
		}
	}
}
