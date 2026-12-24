//ff:func feature=manifest type=helper control=sequence
//ff:what mdApp — app 블록 선언을 값으로(nil은 빈 App)
package manifest

// mdApp returns the declared app block, or an empty one for a nil entry.
func mdApp(a *App) App {
	if a == nil {
		return App{}
	}
	return *a
}
