//ff:func feature=manifest type=helper control=sequence
//ff:what csrfSetting — 명시된 csrf.enabled를 가져온다. 생략하면 nil이다
package manifest

func csrfSetting(in *input) any {
	a := maAuth(in)
	if a == nil || a.CSRF == nil || a.CSRF.Enabled == nil {
		return nil
	}
	return *a.CSRF.Enabled
}
