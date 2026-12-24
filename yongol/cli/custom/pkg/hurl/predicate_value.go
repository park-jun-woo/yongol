//ff:func feature=hurl type=parser control=sequence
//ff:what predicateValue — 술어 값(null, bool, 수, file, hex, base64, 자리표시자, "..", ```..```, `..`, /re/). 실패는 회복 불가
package hurl

// predicateValue reads the value of a predicate. Every failure is
// non-recoverable; one that was recoverable becomes "invalid predicate
// value".
func predicateValue(r *reader) (Value, *parseError) {
	v, err := choice(r, []parseFn[Value]{nullValue, boolValue, number, fileValue, hexBytesValue, base64Value, placeholderValue, quotedValue, multilineValue, backtickValue, regex})
	if err != nil && err.recoverable {
		return v, &parseError{pos: err.pos, kind: errPredicateValue}
	}
	if err != nil {
		return v, withRecoverable(err, false)
	}
	return v, nil
}
