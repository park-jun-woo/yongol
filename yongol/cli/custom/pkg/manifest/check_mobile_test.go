//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 모바일 진단: 바른 블록, 키가 없는 app, 빈 값·빠진 키·빈 목록·모르는 대상·중복, 식별자와 기준 주소의 꼴, 모르는 키·중복 키·타입 오류
package manifest

import (
	"strings"
	"testing"
)

func TestCheckMobile(t *testing.T) {
	const good = "{targets: [android, ios], application_id: com.example.phone, origin: 'https://gateway.example'}"
	swap := func(from, to string) string { return strings.Replace(good, from, to, 1) }
	id := func(s string) string { return swap("com.example.phone", "'"+s+"'") }
	origin := func(s string) string { return swap("'https://gateway.example'", "\""+s+"\"") }
	for _, tc := range []struct{ name, mobile, want string }{
		{"both", good, ""},
		{"android alone", swap(", ios", ""), ""},
		{"ios alone", swap("android, ", ""), ""},
		{"two parts", id("com.phone2"), ""},
		{"port", origin("https://gateway.example:8443"), ""},
		{"ipv4", origin("https://127.0.0.1:8443"), ""},
		{"ipv6", origin("https://[::1]:8443"), ""},

		{"null", "null", "MFV-087 phone.mobile is empty"},
		{"no value", "", "MFV-087 phone.mobile is empty"},
		{"no targets", swap("targets: [android, ios], ", ""), "MFV-087 targets is missing or empty"},
		{"null targets", swap("[android, ios]", "null"), "MFV-087 targets is missing or empty"},
		{"empty targets", swap("[android, ios]", "[]"), "MFV-087 targets is missing or empty"},
		{"null target", swap("ios", "null"), "MFV-087 targets[1] \"\" is neither"},
		{"unknown target", swap("ios", "windows"), "MFV-087 targets[1] \"windows\" is neither"},
		{"upper-case target", swap("ios", "iOS"), "MFV-087 targets[1] \"iOS\" is neither"},
		{"repeated target", swap("ios", "android"), "MFV-087 targets[1] lists \"android\" twice"},

		{"no id", swap("application_id: com.example.phone, ", ""), "MFV-087 application_id is missing"},
		{"null id", swap("com.example.phone", "null"), "MFV-087 application_id is missing"},
		{"one part", id("phone"), "MFV-087 not a reverse domain name"},
		{"upper case", id("com.Example"), "MFV-087 not a reverse domain name"},
		{"digit first", id("com.1example"), "MFV-087 not a reverse domain name"},
		{"hyphen", id("com.my-app"), "MFV-087 not a reverse domain name"},
		{"underscore", id("com.my_app"), "MFV-087 not a reverse domain name"},
		{"empty part", id("com..phone"), "MFV-087 not a reverse domain name"},
		{"trailing dot", id("com.phone."), "MFV-087 not a reverse domain name"},
		{"not ascii", id("com.전화"), "MFV-087 not a reverse domain name"},
		{"trailing newline", swap("com.example.phone", `"com.phone\n"`), "MFV-087 not a reverse domain name"},
		{"kotlin word", id("com.fun.phone"), "MFV-087 the part \"fun\""},
		{"java type", id("com.int.phone"), "MFV-087 the part \"int\""},
		{"java word", id("com.example.synchronized"), "MFV-087 the part \"synchronized\""},
		{"part of a java word", id("com.interior.news"), ""},
		{"swift word", id("com.example.func"), "MFV-087 the part \"func\""},

		{"no origin", swap(", origin: 'https://gateway.example'", ""), "MFV-087 origin is missing"},
		{"http", origin("http://gateway.example"), "MFV-087 is not https://host"},
		{"upper-case scheme", origin("HTTPS://gateway.example"), "MFV-087 is not https://host"},
		{"no scheme", origin("gateway.example"), "MFV-087 is not https://host"},
		{"slash", origin("https://gateway.example/"), "MFV-087 is not https://host"},
		{"path", origin("https://gateway.example/hidden"), "MFV-087 is not https://host"},
		{"user", origin("https://hidden:pw@gateway.example"), "MFV-087 is not https://host"},
		{"empty user", origin("https://@gateway.example"), "MFV-087 is not https://host"},
		{"query", origin("https://gateway.example?hidden"), "MFV-087 is not https://host"},
		{"empty query", origin("https://gateway.example?"), "MFV-087 is not https://host"},
		{"empty fragment", origin("https://gateway.example#"), "MFV-087 is not https://host"},
		{"space", origin("https://gateway.example "), "MFV-087 origin"},
		{"control", origin(`https://gateway.example\n`), "MFV-087 is not https://host"},
		{"no host", origin("https://"), "MFV-087 has no valid host"},
		{"port alone", origin("https://:443"), "MFV-087 has no valid host"},
		{"bad label", origin("https://-a.example"), "MFV-087 has no valid host"},
		{"wildcard", origin("https://*.example"), "MFV-087 has no valid host"},
		{"bad ipv4", origin("https://1.2.3.999"), "MFV-087 has no valid host"},
		{"empty port", origin("https://gateway.example:"), "MFV-087 has a port"},
		{"port zero", origin("https://gateway.example:0"), "MFV-087 has a port"},
		{"large port", origin("https://gateway.example:65536"), "MFV-087 has a port"},

		{"unknown key", swap("targets:", "name: a, targets:"), "MFP-003 unknown key \"name\" in phone.mobile"},
		{"repeated key", swap("targets:", "origin: a, targets:"), "duplicate key \"origin\" in phone.mobile"},
		{"scalar block", "android", "MFP-004 phone.mobile must be a mapping"},
		{"scalar targets", swap("[android, ios]", "android"), "MFP-004 phone.mobile.targets must be a list"},
		{"number id", swap("com.example.phone", "12"), "MFP-004 phone.mobile.application_id must be a string"},
		{"list origin", swap("'https://gateway.example'", "[a]"), "MFP-004 phone.mobile.origin must be a string"},
	} {
		src := baseManifest("", "  rate_limit:\n    Login: {rate: 5, period: 1m}\n  http: {trusted_proxies: ['10.0.0.0/8']}\n", "phone:\n  mobile: "+tc.mobile+"\n")
		var got []string
		for _, d := range specsDiagsBare(t, src) {
			got = append(got, d.Code+" "+d.Message)
		}
		all := strings.Join(got, "\n")
		code, text, _ := strings.Cut(tc.want, " ")
		if !strings.HasPrefix(code, "MF") {
			code, text = CodeDuplicate, tc.want
		}
		if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !strings.HasPrefix(all, code) || !strings.Contains(all, text)) || strings.Contains(all, "hidden") {
			t.Errorf("%s: want one %q, got %v", tc.name, tc.want, got)
		}
	}
	expectFindings(t, md16Mobile(testInput(t, "phone: {mobile: {}}\nadmin: {}\nshop:\n")),
		"phone.mobile.targets", "phone.mobile.application_id", "phone.mobile.origin")
}
