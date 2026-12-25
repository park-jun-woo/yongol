//ff:type feature=generate type=model
//ff:what androidData — templates/android_*.tmpl이 쓰는 값: 모바일 계약과 Kotlin·XML 표기 메서드
package generate

// androidData fills templates/android_*.tmpl. Its methods write the strings
// of the contract as the literals of the generated languages.
type androidData struct {
	mobileData
}
