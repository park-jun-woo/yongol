//ff:func feature=hurl type=parser control=sequence
//ff:what jsonValue — JSON 값 하나(null, bool, 문자열, 수, 자리표시자, 배열, 객체를 차례로 시도)
package hurl

// parseJsonValue reads one JSON value. Hurl JSON also allows a bare placeholder.
// When nothing matches it fails recoverably (from the object attempt).
func parseJsonValue(r *reader) (JSONValue, *parseError) {
	return choice(r, []parseFn[JSONValue]{jsonNull, jsonBoolean, jsonString, jsonNumber, jsonPlaceholder, jsonArray, jsonObject})
}
