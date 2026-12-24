//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what Payload.Schema — $ref를 definitions로 옮긴 완결된 스키마가 재귀 스키마까지 그대로 검증한다. Source는 원문 그대로다
package asyncapi

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestPayloadSchema(t *testing.T) {
	doc, ds := parse("a.yaml", []byte(baseDoc))
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	p := doc.Receives()[0].Message().Payload
	if !strings.Contains(string(p.Source), `"$ref":"#/components/schemas/room"`) || strings.Contains(string(p.Schema), "components") {
		t.Errorf("source %s\nschema %s", p.Source, p.Schema)
	}
	raw, err := jsonschema.UnmarshalJSON(strings.NewReader(string(p.Schema)))
	if err != nil {
		t.Fatal(err)
	}
	schema := mustCompile("payload.json", raw)
	for frame, valid := range map[string]bool{
		`{"type":"join","id":"1","room":"a"}`:                                                     true,
		`{"type":"join","id":"1","room":""}`:                                                      false,
		`{"type":"leave","id":"1","room":"a"}`:                                                    false,
		`{"type":"join","id":"1","room":"a","tree":{"children":[{"children":[]}]}}`:               true,
		`{"type":"join","id":"1","room":"a","tree":{"children":[{"children":[{"children":1}]}]}}`: false,
	} {
		v, err := jsonschema.UnmarshalJSON(strings.NewReader(frame))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(v); (err == nil) != valid {
			t.Errorf("%s: %v", frame, err)
		}
	}
}
