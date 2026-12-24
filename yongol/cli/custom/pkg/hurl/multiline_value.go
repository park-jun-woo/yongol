//ff:func feature=hurl type=parser control=sequence
//ff:what multilineValue — ```언어,속성 ... ``` 여러 줄 글(json, xml, graphql, 일반)
package hurl

// multilineValue reads a multiline string: "```", an optional language
// (json, xml, graphql), optional attributes (escape, novariable), a
// newline, the content and "```".
func multilineValue(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "```"); err != nil {
		return Value{}, err
	}
	v, err := choice(r, []parseFn[Value]{multilineJSON, multilineXML, multilineGraphQL, multilinePlain})
	v.Pos = pos
	return v, err
}
