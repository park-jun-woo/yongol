//ff:func feature=hurl type=parser control=sequence
//ff:what predicate — 선택적 "not "과 술어 함수
package hurl

// parsePredicate reads an optional "not" (followed by spaces) and a parsePredicate
// function.
func parsePredicate(r *reader) (Predicate, *parseError) {
	pos := r.here()
	save := r.idx
	not := false
	if tryLiteral(r, "not") == nil {
		if _, err := oneOrMoreSpaces(r); err == nil {
			not = true
		} else {
			r.idx = save
		}
	}
	op, v, err := predicateFunc(r)
	if err != nil {
		return Predicate{}, err
	}
	return Predicate{Pos: pos, Not: not, Op: op, Value: v}, nil
}
