//ff:func feature=style type=util control=sequence
//ff:what sheets — Set의 시트(앱 시트가 있으면 그 하나)
package style

// sheets returns the app's sheet when present, else nothing.
func sheets(set *Set) []*Sheet {
	if set.Shared == nil {
		return nil
	}
	return []*Sheet{set.Shared}
}
