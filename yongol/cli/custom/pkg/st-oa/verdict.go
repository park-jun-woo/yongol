//ff:type feature=stoa type=model
//ff:what verdict — 스키마에서 필드를 찾은 결과(없다, 있다, 알 수 없다)
package stoa

// verdict is the result of looking a field up in a schema. unknown is a
// schema that accepts any name (free-form object, missing or unresolved
// schema): nothing can be said, so no rule fires.
type verdict int

const (
	missing verdict = iota
	found
	unknown
)
