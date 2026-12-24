//ff:func feature=hurl type=parser control=sequence
//ff:what status — 상태 코드(0 이상 정수) 또는 "*". 아니면 회복 불가
package hurl

// status reads the status code or "*" (any status).
func status(r *reader) (int, bool, *parseError) {
	pos := r.here()
	if tryLiteral(r, "*") == nil {
		return 0, true, nil
	}
	n, err := natural(r)
	if err != nil {
		return 0, false, &parseError{pos: pos, kind: errStatus}
	}
	return int(n), false, nil
}
