//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what certificateField — 따옴표 친 인증서 속성 다섯 가지, 따옴표 없음·모르는 속성·닫는 따옴표 없음은 회복 불가
package hurl

import "testing"

func TestCertificateField(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{`"Subject"`, `1:1 string "Subject"/1`, "", 9},
		{`"Issuer" ==`, `1:1 string "Issuer"/1`, "", 8},
		{`"Start-Date"`, `1:1 string "Start-Date"/1`, "", 12},
		{`"Expire-Date"`, `1:1 string "Expire-Date"/1`, "", 13},
		{`"Serial-Number"`, `1:1 string "Serial-Number"/1`, "", 15},
		{`Subject`, `0:0  ""`, "1:1 fatal Parsing literal: expecting '\"'", 1},
		{`"subject"`, `0:0  ""`, "1:2 fatal Parsing literal: expecting 'Field <Subject>, <Issuer>, <Start-Date>, <Expire-Date> or <Serial-Number>'", 1},
		{`"Subject`, `0:0  ""`, "1:2 fatal Parsing literal: expecting 'Field <Subject>, <Issuer>, <Start-Date>, <Expire-Date> or <Serial-Number>'", 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := certificateField(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("certificateField(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
