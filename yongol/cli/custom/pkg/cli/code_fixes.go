//ff:func feature=cli type=util control=iteration dimension=1
//ff:what codeFixes — 모든 SSOT와 교차 검사 패키지, yongl 자체(YGC), 사용자 코드(TS) codes.yaml의 코드 → 고치는 법(fix). 진단에 Advice가 없을 때 쓴다
package cli

// codeFixes maps every code of every SSOT, of the cross check packages
// (crosses), of yongl itself (cli) and of the user Go code (tsCode: no
// SSOT commands, but yongl check reads it) to the fix its codes.yaml
// gives, so that a diagnostic without its own Advice still prints how to
// fix it.
func codeFixes() map[string]string {
	out := map[string]string{}
	for i := range ssots {
		addFixes(out, &ssots[i])
	}
	for i := range crosses {
		addFixes(out, &crosses[i])
	}
	addFixes(out, &cli)
	addFixes(out, &tsCode)
	return out
}
