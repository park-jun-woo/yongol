//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.callArgName — '문자열'·"따옴표 식별자"는 내용을, 점 이름은 그대로 이름으로 읽고 나머지는 거절하는지
package postgres

import "testing"

func TestSourceFileCallArgName(t *testing.T) {
	cases := []struct {
		name        string
		sql         string
		first, last int
		wantName    string
		wantIdent   string
		wantQuoted  bool
		wantOK      bool
	}{
		{"string", "'it''s'", 0, 0, "it's", "it's", true, true},
		{"broken string", "'a'\n'b'", 0, 0, "", "", true, false},
		{"escape string", "E'x'", 0, 0, "", "", false, false},
		{"quoted identifier", `"a""b"`, 0, 0, `a"b`, `"a""b"`, true, true},
		{"bare name", "User_ID", 0, 0, "User_ID", "User_ID", false, true},
		{"dotted name", "u.id", 0, 2, "u.id", "u.id", false, true},
		{"string among tokens", "'a' b", 0, 1, "", "", false, false},
		{"quoted identifier among tokens", `"a" b`, 0, 1, "", "", false, false},
		{"number", "1", 0, 0, "", "", false, false},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		name, ident, quoted, ok := f.callArgName(tc.first, tc.last)
		if name != tc.wantName || ident != tc.wantIdent || quoted != tc.wantQuoted || ok != tc.wantOK {
			t.Errorf("%s: callArgName = (%q, %q, %v, %v), want (%q, %q, %v, %v)", tc.name, name, ident, quoted, ok, tc.wantName, tc.wantIdent, tc.wantQuoted, tc.wantOK)
		}
	}
}
