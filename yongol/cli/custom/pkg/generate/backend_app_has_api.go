//ff:func feature=generate type=accessor control=sequence
//ff:what backendApp.hasAPI — app에 읽은 OpenAPI 문서가 있는지
package generate

// hasAPI reports whether a has a parsed OpenAPI document.
func (a backendApp) hasAPI() bool {
	return a.App.OpenAPI != nil && a.App.OpenAPI.T != nil
}
