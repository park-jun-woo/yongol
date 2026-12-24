//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what sourceFile.isDottedName — 공백 없는 a, a.b.c만 이름으로 보고 띄어 쓴·끝이 점인·숫자·따옴표·다른 기호가 낀 꼴은 거절하는지
package postgres

import "testing"

func TestSourceFileIsDottedName(t *testing.T) {
	cases := []struct {
		name        string
		sql         string
		first, last int
		want        bool
	}{
		{"one word", "a", 0, 0, true},
		{"keyword", "select", 0, 0, true},
		{"three parts", "a.b.c", 0, 4, true},
		{"ends with dot", "a.", 0, 1, false},
		{"space before dot", "a .b", 0, 2, false},
		{"starts with dot", ".a", 0, 1, false},
		{"number part", "1", 0, 0, false},
		{"quoted part", `a."b"`, 0, 2, false},
		{"operator instead of dot", "a+b", 0, 2, false},
		{"word instead of dot", "a.b.c", 1, 3, false},
	}
	for _, tc := range cases {
		f := testFile(t, tc.sql)
		if got := f.isDottedName(tc.first, tc.last); got != tc.want {
			t.Errorf("%s: isDottedName(%d, %d) = %v, want %v", tc.name, tc.first, tc.last, got, tc.want)
		}
	}
}
