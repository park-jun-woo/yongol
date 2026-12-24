//ff:func feature=hurl type=parser control=sequence
//ff:what number — 정수 또는 소수(술어 값·변수 값). 숫자가 없으면 회복 가능
package hurl

// number reads an integer or a float ("-"? digits ("." digits)?). No digit
// fails recoverably; a leading zero followed by digits, or "." without
// digits, fails non-recoverably. Text keeps the source spelling.
func number(r *reader) (Value, *parseError) {
	start := r.idx
	pos := r.here()
	_ = tryLiteral(r, "-")
	digits := r.readWhile(isDigit)
	if digits == "" {
		return Value{}, &parseError{pos: r.here(), recoverable: true, kind: errExpecting, arg: "number"}
	}
	if len(digits) > 1 && digits[0] == '0' {
		return Value{}, &parseError{pos: r.here(), kind: errExpecting, arg: "natural"}
	}
	if tryLiteral(r, ".") != nil {
		return Value{Pos: pos, Kind: KindInteger, Text: r.readFrom(start)}, nil
	}
	if r.readWhile(isDigit) == "" {
		return Value{}, &parseError{pos: r.here(), kind: errExpecting, arg: "decimal digits"}
	}
	return Value{Pos: pos, Kind: KindFloat, Text: r.readFrom(start)}, nil
}
