//ff:func feature=tangdown type=rule control=sequence
//ff:what validGateStatus — 전이 거절은 잘못된 요청(400) 또는 상태 충돌(409), 일반 관문은 자유
package tangdown

func validGateStatus(want, got string) bool {
	return want == "" || got == want || (want == gateConflict && got == "400")
}
