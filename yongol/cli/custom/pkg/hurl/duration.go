//ff:func feature=hurl type=parser control=sequence
//ff:what duration — 0 이상 정수와 선택적 단위(ms, s, m). 다른 단위는 회복 불가
package hurl

// duration reads a natural number and an optional unit: ms, s or m.
func duration(r *reader) (Value, *parseError) {
	start := r.idx
	pos := r.here()
	if _, err := natural(r); err != nil {
		return Value{}, err
	}
	unitPos := r.here()
	unit := r.readWhile(func(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') })
	if unit != "" && unit != "ms" && unit != "s" && unit != "m" {
		return Value{}, &parseError{pos: unitPos, kind: errInvalidDurationUnit, arg: unit}
	}
	return Value{Pos: pos, Kind: KindDuration, Text: r.readFrom(start)}, nil
}
