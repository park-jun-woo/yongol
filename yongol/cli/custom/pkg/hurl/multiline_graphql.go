//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what multilineGraphQL — ```graphql 여러 줄 글(줄 머리의 variables {...} 가 있으면 변수로)
package hurl

// multilineGraphQL reads the rest of a "```graphql" multiline string. A
// line starting with "variables" followed by a JSON object ends the query;
// the object becomes Variables. With variables, hurl_core drops the
// attributes ("```graphql,escape"); that is reported as ignored input.
func multilineGraphQL(r *reader) (Value, *parseError) {
	lang := r.here()
	head, err := graphQLHead(r)
	if err != nil {
		return Value{}, err
	}
	pos := r.here()
	var chars []encChar
	var vars *JSONValue
	end := r.here()
	for vars == nil && !atFence(r) {
		at := r.here()
		c, _ := r.read()
		chars = append(chars, encChar{c: c, s: string(c), pos: at})
		end = r.here()
		if vars, err = graphQLVariablesAfter(r, c); err != nil {
			return Value{}, err
		}
	}
	if vars == nil {
		end = r.here()
	}
	if err := literal(r, "```"); err != nil {
		return Value{}, err
	}
	parts, err := templatize(r, chars, end)
	head.Template = &Template{Pos: pos, Parts: parts}
	head.Variables = vars
	if vars != nil && len(head.Attributes) > 0 {
		r.ignore(lang, "Hurl 6.0.0 drops the attributes "+joinComma(head.Attributes)+" of a GraphQL multiline string that has variables")
		head.Attributes = nil
	}
	return head, err
}
