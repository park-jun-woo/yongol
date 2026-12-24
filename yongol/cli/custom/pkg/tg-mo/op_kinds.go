//ff:type feature=tgmo type=model
//ff:what opKinds — operation 하나가 채우는 request·query 루트의 필드별 값 꼴(squash 이름으로, 꼴이 갈리면 모름)
package tgmo

// opKinds is what the generated bridge of one operation writes under the
// reserved roots: the value kind of every request field (path, query,
// header and cookie parameters and body properties) and query field (the
// non-path parameters), keyed by squashed name. A name whose sources
// disagree maps to valueUnknown.
type opKinds struct {
	Request map[string]valueKind
	Query   map[string]valueKind
}
