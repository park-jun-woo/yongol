//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 엄격 YAML과 판: 진단마다 줄:바이트 열까지 맞고, 앞 단계의 진단이 있으면 뒤 단계는 돌지 않는다
package asyncapi

import "testing"

func TestParseStrict(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"base", baseDoc, ""},
		{"empty", "", "0:0 AAP-006"},
		{"null document", "---\n", "2:1 AAP-006"},
		{"list", "[1]\n", "1:1 AAP-006"},
		{"no version", "info: {}\n", "1:1 AAP-006"},
		{"version", "asyncapi: 3.0.0\nfoo: 1\n", "1:11 AAP-006"},
		{"version number", "asyncapi: 3.1\n", "1:11 AAP-006"},
		{"syntax", "asyncapi: 3.1.0\ninfo: [\n", "2:0 AAP-002"},
		{"two documents", baseDoc + "---\na: 1\n", "85:1 AAP-003"},
		{"duplicate after hangul", "asyncapi: 3.1.0\ninfo: {title: 가, title: b}\n", "2:20 AAP-004"},
		{"merge", "a: &x {b: 1}\nc: {<<: *x}\n", "2:5 AAP-005, 2:9 AAP-005"},
		{"alias key", "a: &x b\n*x : 1\n", "2:1 AAP-005"},
		{"number key", "1: a\n", "1:1 AAP-002"},
		{"nan", "a: .nan\n", "1:4 AAP-002"},
		{"binary", "a: !!binary aGk=\n", "1:4 AAP-002"},
		{"tagged date", "a: !!timestamp 2026-01-01\n", "1:4 AAP-002"},
		{"bad int", "a: !!int x\n", "1:4 AAP-002"},
		{"custom tags", "a: !x {b: 1}\nc: !y [1]\n", "1:4 AAP-002, 2:4 AAP-002"},
	} {
		doc, ds := parse("a.yaml", []byte(tc.src))
		if got := diagLines(ds); got != tc.want || (doc == nil) != (tc.want != "") {
			t.Errorf("%s: got %s, want %s (%v)", tc.name, got, tc.want, ds)
		}
	}
}
