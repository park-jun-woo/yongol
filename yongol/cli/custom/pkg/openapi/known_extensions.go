//ff:func feature=openapi type=util control=sequence
//ff:what knownExtensions — yongol이 읽는 x-yongol* 확장과 그것이 붙는 kin-openapi 요소 이름
package openapi

// knownExtensions maps every x-yongol* extension yongol reads to the
// kin-openapi type it belongs on. Any other x-yongol* key, or a known one
// on another element, is reported (OAV-002) instead of being
// ignored. Other x-* keys are the author's own and are left alone.
func knownExtensions() map[string]string {
	return map[string]string{
		extensionPrefix + "-token-type": "Operation", // JWT typ the operation accepts (e.g. mfa_pending)
		observeKey:                      "T",         // document root: routes the server answers outside its operations
	}
}
