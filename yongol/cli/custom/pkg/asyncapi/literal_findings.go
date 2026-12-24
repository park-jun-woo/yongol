//ff:func feature=asyncapi type=rule control=sequence
//ff:what literalFindings — 글자 그대로 적은 메시지 값(객체·배열 안쪽 포함)을 payload 스키마의 const·형과 대조. 맥락에서 읽은 값은 보지 않는다
package asyncapi

import (
	"bytes"
	"encoding/json"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// literalFindings compares the values the statement e writes in place in
// fields with the payload schema of m.
func literalFindings(m *Message, e tangdown.OpExec, fields []ast.DoArg, code, op string) []diagnostic.Diagnostic {
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(m.Payload.Schema))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		panic(err) // Schema is the JSON this package wrote (reader.bundle)
	}
	definitions, _ := root["definitions"].(map[string]any)
	delete(root, "const") // the whole message: fields may leave out what generated code fills
	c := literalCheck{message: m, exec: e, definitions: definitions, code: code, op: op}
	c.value("", ast.DoArg{Kind: ast.ObjectArg, Items: fields}, root)
	return c.out
}
