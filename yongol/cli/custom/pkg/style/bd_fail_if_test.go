//ff:func feature=style type=test-helper control=sequence
//ff:what bdFailIf — 가짜 CLI 본문 한 줄: 입력 파일에 문자열이 있으면 Tailwind 오류를 내고 멈춘다
package style

// bdFailIf is a bdFakeCLI body line: when the input sheet contains needle
// (fixed string), the fake CLI fails with message.
func bdFailIf(needle, message string) string {
	return "if grep -qF -e '" + needle + "' \"$in\"; then fail '" + message + "'; fi\n"
}
