//ff:func feature=generate type=util control=sequence
//ff:what apiImport — app의 oapi-codegen 패키지 import 경로(internal/api/<app 패키지>)
package generate

// apiImport is the import path of the oapi-codegen package of the app
// whose Go package name is app (appPkg): module/internal/api/<app>.
func apiImport(module, app string) string {
	return module + "/internal/api/" + app
}
