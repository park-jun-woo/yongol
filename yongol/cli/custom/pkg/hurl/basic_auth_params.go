//ff:func feature=hurl type=parser control=sequence
//ff:what basicAuthParams — [BasicAuth]의 선택적 "사용자: 암호" 한 줄
package hurl

// basicAuthParams reads the optional "user: password" line of [BasicAuth].
func basicAuthParams(r *reader) ([]KeyValue, *parseError) {
	kv, ok, err := optional(r, parseKeyValue)
	if err != nil || !ok {
		return nil, err
	}
	return []KeyValue{kv}, nil
}
