//ff:func feature=hurl type=parser control=sequence
//ff:what keyValue — "키: 값" 한 줄(헤더, 쿼리·폼·쿠키 항목). 키나 ":"가 없으면 회복 가능
package hurl

// parseKeyValue reads one "key: value" line after optional blank lines. A
// missing key or ":" fails recoverably (the line is something else).
func parseKeyValue(r *reader) (KeyValue, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	key, err := keyColon(r)
	if err != nil {
		return KeyValue{}, err
	}
	value, err := unquotedTemplate(r)
	if err != nil {
		return KeyValue{}, err
	}
	if err := lineTerminator(r); err != nil {
		return KeyValue{}, err
	}
	return KeyValue{Pos: pos, Key: key, Value: value}, nil
}
