//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mx02Sizes — 크기 문자열(body/multipart/header 한도와 overrides)이 ParseSize로 읽히지 않는다
package manifest

// mx02Sizes finds size strings the generator's ParseSize cannot read (R-50).
func mx02Sizes(in *input) []Finding {
	h := in.m.Backend.HTTP
	if h == nil {
		return nil
	}
	var out []Finding
	out = append(out, mxSizeFinding("backend.http.body_limit", h.BodyLimit)...)
	out = append(out, mxSizeFinding("backend.http.multipart_limit", h.MultipartLimit)...)
	out = append(out, mxSizeFinding("backend.http.header_limit", h.HeaderLimit)...)
	for _, op := range sortedKeys(h.Overrides) {
		o := h.Overrides[op]
		if o == nil {
			continue
		}
		out = append(out, mxSizeFinding("backend.http.overrides."+op+".body_limit", o.BodyLimit)...)
		out = append(out, mxSizeFinding("backend.http.overrides."+op+".multipart_limit", o.MultipartLimit)...)
	}
	return out
}
