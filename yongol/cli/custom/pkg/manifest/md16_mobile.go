//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md16Mobile — <app>.mobile이 빈 값이거나 targets·application_id·origin 중 하나가 없거나 쓸 수 없다
package manifest

// md16Mobile finds a mobile block written without a value, and every key of
// a block that no phone app could be built from. An app without the key is
// left alone.
func md16Mobile(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		path := n + ".mobile"
		m := mdApp(in.m.Apps[n]).Mobile
		if m == nil && in.written(path) {
			out = append(out, Finding{Path: path, Message: path + " is empty; write targets, application_id and origin, or remove the key"})
		}
		if m == nil {
			continue
		}
		out = append(out, mdMobileTargets(path+".targets", m.Targets)...)
		if p := mdApplicationIDProblem(m.ApplicationID); p != "" {
			out = append(out, Finding{Path: path + ".application_id", Message: path + ".application_id " + p})
		}
		if p := mdOriginProblem(m.Origin); p != "" {
			out = append(out, Finding{Path: path + ".origin", Message: path + ".origin " + p})
		}
	}
	return out
}
