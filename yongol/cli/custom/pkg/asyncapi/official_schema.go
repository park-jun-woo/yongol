//ff:func feature=asyncapi type=parser control=sequence
//ff:what officialSchema — 패키지에 넣은 공식 AsyncAPI 3.1.0 JSON Schema를 한 번만 컴파일한다
package asyncapi

import (
	"bytes"
	_ "embed"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// schemaJSON is the official AsyncAPI 3.1.0 JSON Schema bundle, unchanged.
//
//go:embed asyncapi-3.1.0.schema.json
var schemaJSON []byte

var officialSchema = sync.OnceValue(func() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaJSON))
	if err != nil {
		panic(err)
	}
	return mustCompile("http://asyncapi.com/definitions/3.1.0/asyncapi.json", doc)
})
