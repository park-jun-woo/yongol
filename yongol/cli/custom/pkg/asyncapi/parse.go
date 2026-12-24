//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what parse — 단계를 차례로 돌려 Document를 만든다. 진단을 낸 단계에서 멈춘다
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func parse(path string, data []byte) (*Document, []diagnostic.Diagnostic) {
	r := &reader{file: path, data: data, messages: map[string]*Message{}}
	for _, stage := range []func(){r.readYAML, r.checkVersion, r.checkSpec, r.readRole, r.readShape, r.readPayloads, r.checkChannels} {
		stage()
		if len(r.diags) > 0 {
			diagnostic.Sort(r.diags)
			return nil, r.diags
		}
	}
	return r.doc, nil
}
