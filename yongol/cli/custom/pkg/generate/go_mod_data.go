//ff:type feature=generate type=model
//ff:what goModData — 생성 백엔드 go.mod 템플릿 값(모듈, tangdown 필요 여부, 로컬 replace)
package generate

// goModData fills templates/go.mod.tmpl.
type goModData struct {
	Module   string        // manifest backend.module
	Tangdown bool          // generated code imports tangdown
	Replaces []replaceData // local checkouts yongl was built from (localModuleDir)
	CLI      bool          // the project declares OpenCLI: Cobra
	HTTP     bool          // the project declares OpenAPI: oapi-codegen
	WS       bool          // an app is a WebSocket server: coder/websocket, jsonschema
	Client   bool          // an app is a WebSocket client: jsonschema
	OIDC     bool          // backend.auth.oidc: the OpenID Connect client
}
