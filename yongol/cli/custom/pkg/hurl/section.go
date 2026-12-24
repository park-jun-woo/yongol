//ff:type feature=hurl type=model
//ff:what Section — [이름] 구역 하나와 그 안의 항목(종류에 맞는 필드 하나만 찬다)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Section is one "[Name]" block. Pos is the "[". Name keeps the spelling
// used in the file; Kind folds the aliases. Only the field matching Kind is
// filled: Params for query, form, cookies and basicauth (at most one
// entry), Multipart, Options, Captures or Asserts.
type Section struct {
	diagnostic.Pos
	Name      string
	Kind      SectionKind
	Params    []KeyValue
	Multipart []MultipartParam
	Options   []Option
	Captures  []Capture
	Asserts   []Assert
}
