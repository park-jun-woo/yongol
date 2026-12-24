//ff:type feature=tgmo type=model
//ff:what paramUse — SQL 안 매개변수 자리 하나가 무엇에 묶였나(형 변환·LIMIT의 꼴, INSERT·UPDATE 대상 열, 비교 상대 열 참조)
package tgmo

// paramUse is one occurrence of parameter $Number in a context that says
// its type: Fixed with Kind for a cast or LIMIT/OFFSET; Table (and
// Schema) with Column for a column of an INSERT or UPDATE target; else
// the column reference Qual.Column on the other side of a comparison,
// IN, LIKE or COALESCE.
type paramUse struct {
	Number int
	Fixed  bool
	Kind   targetKind
	Schema string
	Table  string
	Qual   string
	Column string
}
