//ff:func feature=asyncapi type=parser control=sequence
//ff:what ParseClientFile — asyncapi를 열지 않는 app의 문서를 읽는다. ws·wss면 바깥 서버의 클라이언트 계약으로 검사하고, 다른 중개자의 문서면 읽지 않은 것으로 둔다
package asyncapi

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseClientFile reads the document at path of an app that does not open
// AsyncAPI (manifest.Manifest.AsyncClients) as ParseFile does, but a ws or
// wss server is one the app connects to. The document of any other broker
// is left alone, as in every project that does not declare asyncapi: both
// results are nil.
func ParseClientFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ParseFile(path)
	}
	r := &reader{file: path, data: data, dials: true, messages: map[string]*Message{}}
	doc, diags := r.read()
	if r.root != nil && !r.namesSocket() {
		return nil, nil
	}
	return doc, diags
}
