//ff:func feature=generate type=util control=sequence
//ff:what appPkg — app 이름의 Go 패키지 이름('-'를 뺀 것): internal/api/<pkg>, internal/tangdown/<pkg>
package generate

import "strings"

// appPkg is the Go package name of the app name: the lower-case kebab
// name with its '-' removed (public-site → publicsite). The generated
// backend writes the app's oapi-codegen package to internal/api/<pkg> and
// its TANGDOWN packages under internal/tangdown/<pkg>.
func appPkg(name string) string {
	return strings.ReplaceAll(name, "-", "")
}
