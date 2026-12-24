//ff:func feature=stoa type=util control=selection
//ff:what outSchema — 요소가 data-out으로 내보내는 값의 스키마: fetch·action은 2xx 응답(이름이면 그 필드), 컴포넌트는 계약의 이벤트
package stoa

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml"
)

// outSchema is the schema of what el writes under name: for fetch and
// action the 2xx response body ("" for the whole body) or its field name,
// for a component the payload of its event name in the contract. nil when
// it is not known.
func outSchema(in *input, sc *scope, el *stml.Element, name string) *openapi3.Schema {
	switch el.Kind {
	case stml.KindFetch, stml.KindAction:
		o, ok := in.Ops[opKey{App: sc.App, ID: el.Name}]
		if !ok {
			return nil
		}
		s, _ := responseSchema(o.Op)
		return fieldSchema(s, name)
	case stml.KindComponent:
		c := sc.Contracts[el.Name]
		if c == nil {
			return nil
		}
		return contractSchema(in.Docs[sc.App], c.Events[name])
	}
	return nil
}
