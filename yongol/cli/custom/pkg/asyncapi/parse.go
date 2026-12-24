//ff:func feature=asyncapi type=parser control=sequence
//ff:what parse — 문서를 읽는다. ws·wss는 이 app이 여는 서버로 본다
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func parse(path string, data []byte) (*Document, []diagnostic.Diagnostic) {
	r := &reader{file: path, data: data, messages: map[string]*Message{}}
	return r.read()
}
