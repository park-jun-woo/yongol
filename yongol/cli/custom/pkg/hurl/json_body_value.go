//ff:func feature=hurl type=parser control=sequence
//ff:what jsonBodyValue — JSON 본문을 json Value로
package hurl

// jsonBodyValue reads a JSON body.
func jsonBodyValue(r *reader) (Value, *parseError) {
	v, err := parseJsonValue(r)
	if err != nil {
		return Value{}, err
	}
	return Value{Pos: v.Pos, Kind: KindJSON, JSON: &v}, nil
}
