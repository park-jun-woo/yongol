//ff:func feature=style type=rule control=sequence
//ff:what withTheme — 앱 시트의 테마로 판정한다(시트가 없으면 판정하지 않는다)
package style

// withTheme runs judge on the theme of the app's sheet. No sheet, no
// findings.
func withTheme(set *Set, judge func(theme) []finding) []finding {
	if set.Shared == nil {
		return nil
	}
	return judge(theme{Tokens: mergeTokens(set.Shared.Tokens)})
}
