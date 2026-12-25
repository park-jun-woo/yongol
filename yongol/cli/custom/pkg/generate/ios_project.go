//ff:type feature=generate type=model
//ff:what iosProject — iPhone 앱 템플릿의 값: 두 플랫폼 공통 값과 App/에 생성하는 Swift 파일 이름
package generate

// iosProject is what the templates of the iPhone app take. Sources are the
// names of the generated files of App.
type iosProject struct {
	mobileData
	Sources []string
}
