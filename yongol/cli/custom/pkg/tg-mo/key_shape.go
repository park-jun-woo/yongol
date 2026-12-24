//ff:type feature=tgmo type=model
//ff:what keyShape — 문서 안 맥락 키 하나에 쓴 모델 결과의 키 집합과 쿼리 이름(모르는 쓰기가 있으면 Opaque)
package tgmo

// keyShape is what a document writes to one top-level context key: the
// result keys of the model queries written there (Keys, their union)
// and those queries' names. Opaque is set when some do writes the key
// with a value whose keys are not known from a model query.
type keyShape struct {
	Keys    map[string]bool
	Queries []string
	Opaque  bool
}
