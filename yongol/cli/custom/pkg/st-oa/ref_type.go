//ff:func feature=stoa type=util control=selection
//ff:what refType — ctx 참조의 형: route·query·env는 글자, current-claim·carry·session은 모름, 그 밖은 쓰는 요소의 응답·이벤트 스키마(두 단이면 그 필드)
package stoa

import "github.com/park-jun-woo/stml"

// refType is the type of the value ctx[...] reads in sc. Route and query
// values are URL text, env values are text, claims and carried values are
// not typed anywhere (unknown). Any other key has the type of what writes
// it: a response, a response field or an event payload; a second step is
// a top-level field of that.
func refType(in *input, sc *scope, r *stml.CtxRef) *vtype {
	switch r.Path[0] {
	case stml.KeyRoute, stml.KeyQuery:
		return &vtype{Kinds: []string{"string"}, URL: true}
	case stml.KeyEnv:
		return &vtype{Kinds: []string{"string"}}
	case stml.KeyCurrentClaim, stml.KeyCarry, stml.KeySession:
		return nil
	}
	s := keySchema(in, sc, r.Path[0])
	if len(r.Path) == 2 {
		s = fieldSchema(s, r.Path[1])
	}
	return typeOf(s)
}
