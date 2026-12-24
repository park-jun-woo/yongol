//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mc03MaxAge — backend.cors와 <app>.cors의 max_age가 읽히지 않거나 음수
package manifest

// mc03MaxAge finds an unreadable or negative max_age in backend.cors and <app>.cors.
func mc03MaxAge(in *input) []Finding {
	out := mcMaxAgeFinding("backend.cors", in.m.Backend.CORS)
	for _, n := range sortedKeys(in.m.Apps) {
		if a := in.m.Apps[n]; a != nil {
			out = append(out, mcMaxAgeFinding(n+".cors", a.CORS)...)
		}
	}
	return out
}
