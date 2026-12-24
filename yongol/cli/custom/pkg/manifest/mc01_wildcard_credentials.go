//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mc01WildcardCredentials — backend.cors와 <app>.cors에서 와일드카드 출처와 자격 증명을 함께 쓴다
package manifest

// mc01WildcardCredentials finds a wildcard origin with credentials in
// backend.cors and <app>.cors. cors.enabled is not read (graph: X-CORS-OFF).
func mc01WildcardCredentials(in *input) []Finding {
	out := mcWildcardFinding("backend.cors", in.m.Backend.CORS)
	for _, n := range sortedKeys(in.m.Apps) {
		if a := in.m.Apps[n]; a != nil {
			out = append(out, mcWildcardFinding(n+".cors", a.CORS)...)
		}
	}
	return out
}
