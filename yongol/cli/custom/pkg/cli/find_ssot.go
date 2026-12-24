//ff:func feature=cli type=util control=iteration dimension=1
//ff:what findSSOT — 이름으로 SSOT를 찾는다(없으면 nil)
package cli

// findSSOT returns the SSOT called name, or nil.
func findSSOT(name string) *ssot {
	for i := range ssots {
		if ssots[i].Name == name {
			return &ssots[i]
		}
	}
	return nil
}
