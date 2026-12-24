//ff:func feature=generate type=accessor control=sequence
//ff:what cliData.Auth — 서버와 함께 쓰는 명령 진입점의 인증 값(명령만 있는 프로젝트면 nil)
package generate

// Auth returns the auth values the entry point shares with the servers of
// the project: its flows may issue and check the same tokens. It is nil
// without auth and in a project of commands alone.
func (d cliData) Auth() *authData {
	if d.Server == nil {
		return nil
	}
	return d.Server.Auth
}
