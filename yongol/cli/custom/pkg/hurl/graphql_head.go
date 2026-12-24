//ff:func feature=hurl type=parser control=sequence
//ff:what graphQLHead — "graphql", 공백, 선택적 ",", 속성, 줄바꿈
package hurl

// graphQLHead reads "graphql", spaces, an optional ",", attributes and the
// newline of a graphql multiline string.
func graphQLHead(r *reader) (Value, *parseError) {
	if err := tryLiteral(r, "graphql"); err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	_ = tryLiteral(r, ",")
	attrs, err := multilineAttributes(r)
	if err != nil {
		return Value{}, err
	}
	if err := newline(r); err != nil {
		return Value{}, err
	}
	return Value{Kind: KindMultiline, Lang: "graphql", Attributes: attrs}, nil
}
