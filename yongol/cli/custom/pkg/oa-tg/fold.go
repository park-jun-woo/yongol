//ff:func feature=oatg type=util control=sequence
//ff:what fold — 이름 맞춤 꼴: ASCII 소문자로 바꾸고 "-"·"_"를 뺀다(생성 서버의 convert.Fit과 같은 맞춤)
package oatg

import "strings"

// fold is the form names are matched in, the way the generated server
// fits values (convert.Fit): ASCII lower case with "-" and "_" removed,
// so reauth-token, reauth_token and reauthToken are one name.
func fold(name string) string {
	return strings.NewReplacer("-", "", "_", "").Replace(strings.ToLower(name))
}
