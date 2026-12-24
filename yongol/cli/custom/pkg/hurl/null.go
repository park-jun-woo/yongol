//ff:func feature=hurl type=parser control=sequence
//ff:what null — "null"을 읽는다(아니면 회복 가능한 실패)
package hurl

// null reads "null".
func null(r *reader) (struct{}, *parseError) {
	return struct{}{}, tryLiteral(r, "null")
}
