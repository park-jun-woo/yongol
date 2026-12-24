//ff:func feature=hurl type=parser control=sequence
//ff:what fileParam — multipart의 "이름: file,경로; 형식" 한 줄
package hurl

// fileParam reads one "name: file,path; type" multipart line.
func fileParam(r *reader) (MultipartParam, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	name, err := keyColon(r)
	if err != nil {
		return MultipartParam{}, err
	}
	file, ct, err := multipartFile(r)
	if err != nil {
		return MultipartParam{}, err
	}
	if err := lineTerminator(r); err != nil {
		return MultipartParam{}, err
	}
	return MultipartParam{Pos: pos, Name: name, File: &file, ContentType: ct}, nil
}
