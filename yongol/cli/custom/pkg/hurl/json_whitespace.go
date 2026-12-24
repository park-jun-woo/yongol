//ff:func feature=hurl type=parser control=sequence
//ff:what jsonWhitespace — JSON 공백을 모두 읽는다
package hurl

// jsonWhitespace reads every JSON whitespace character at the cursor.
func jsonWhitespace(r *reader) {
	r.readWhile(isJSONWhitespace)
}
