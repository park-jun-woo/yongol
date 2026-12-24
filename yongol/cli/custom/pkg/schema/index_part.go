//ff:type feature=schema type=model
//ff:what IndexPart — 인덱스 키 하나(열 이름 또는 식)
package schema

// IndexPart is one key of an index.
type IndexPart struct {
	Column string // column name when the key is a plain column; empty for an expression key
	Source string // the key as written, including any ordering/opclass (e.g. "lower(email)", "created_at DESC")
}
