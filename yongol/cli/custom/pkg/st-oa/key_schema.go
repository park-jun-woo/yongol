//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what keySchema — 예약 키 아닌 ctx 키의 스키마: 같은 페이지(레이아웃)에서 그 키를 쓰는 요소가 하나면 그 요소가 내보내는 값
package stoa

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml"
)

// keySchema is the schema of the non-reserved ctx key written in sc: what
// the one element writing it sends out (response, response field or event
// payload). nil when no element or more than one writes the key (STML
// reports those, STV-044 and STV-047) or the schema is not known.
func keySchema(in *input, sc *scope, key string) *openapi3.Schema {
	var writer *stml.Element
	name := ""
	for _, el := range sc.Elements {
		n, ok := writeName(el, key)
		if !ok {
			continue
		}
		if writer != nil {
			return nil
		}
		writer, name = el, n
	}
	if writer == nil {
		return nil
	}
	return outSchema(in, sc, writer, name)
}
