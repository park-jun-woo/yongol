//ff:func feature=hurl type=parser control=sequence
//ff:what natural — 0 이상 정수(앞자리 0 금지, uint64). 숫자가 없으면 회복 가능
package hurl

import "strconv"

// natural reads a non-negative integer. No leading digit fails
// recoverably; a leading zero followed by digits, or a value beyond uint64,
// fails non-recoverably.
func natural(r *reader) (uint64, *parseError) {
	pos := r.here()
	c, ok := r.read()
	if !ok || !isDigit(c) {
		return 0, &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "natural"}
	}
	after := r.here()
	rest := r.readWhile(isDigit)
	if c == '0' && rest != "" {
		return 0, &parseError{pos: after, kind: errExpecting, arg: "natural"}
	}
	v, err := strconv.ParseUint(string(c)+rest, 10, 64)
	if err != nil {
		return 0, &parseError{pos: after, kind: errExpecting, arg: "natural"}
	}
	return v, nil
}
