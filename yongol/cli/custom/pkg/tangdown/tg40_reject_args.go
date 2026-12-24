//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-040 — 거절(`error`.`Response`)에 code·message 인자가 없거나, code가 정수·message가 문자열이 아니다
package tangdown

// tg40RejectArgs finds rejections whose code or message argument is
// missing or a literal of the wrong kind (rejectArgProblems): tangstd
// errors.Response then returns a plain error and the generated handler
// answers 500 (legacy S-13, S-17, S-20, S-68).
func tg40RejectArgs(d *Document) []finding {
	var out []finding
	for _, e := range d.execs() {
		if d.isReject(e) {
			out = append(out, rejectArgProblems(e)...)
		}
	}
	return out
}
