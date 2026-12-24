//ff:type feature=external type=model
//ff:what Report — yongl import 한 번의 결과: 패키지 이름, 만든 함수, 건너뛴 operation과 까닭, 다시 쓰지 않은 옛 생성 파일
package external

// Report is what Generate did: the Go Package name, the generated Funcs
// (in registry order), the Skipped operations (one "<method> <path>:
// <reason>" each) and the Stale files: .go files of an earlier import in
// the output folder that this import did not write (they still compile and
// are no longer in Funcs; remove them).
type Report struct {
	Package string
	Funcs   []string
	Skipped []string
	Stale   []string
}
