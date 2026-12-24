//ff:func feature=hurl type=parser control=sequence
//ff:what multipartParam — multipart 한 줄(파일 항목을 먼저, 아니면 "이름: 값")
package hurl

// parseMultipartParam reads one multipart line: a file parameter or else a
// plain "name: value".
func parseMultipartParam(r *reader) (MultipartParam, *parseError) {
	save := r.idx
	p, err := fileParam(r)
	if err == nil || !err.recoverable {
		return p, err
	}
	r.idx = save
	kv, err := parseKeyValue(r)
	if err != nil {
		return MultipartParam{}, err
	}
	return MultipartParam{Pos: kv.Pos, Name: kv.Key, Value: &kv.Value}, nil
}
