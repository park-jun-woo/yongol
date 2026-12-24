//ff:type feature=style type=model
//ff:what theme — 앱이 실제로 쓰는 토큰 묶음(앱 시트의 토큰, 같은 이름은 마지막 선언)
package style

// theme is the effective token list of the app: the tokens of the app's
// sheet, one per name (mergeTokens).
type theme struct {
	Tokens []Token
}
