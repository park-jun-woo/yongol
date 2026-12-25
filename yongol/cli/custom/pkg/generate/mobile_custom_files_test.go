//ff:type feature=generate type=test
//ff:what mobileCustomFiles — phone의 custom/android·custom/ios 사용자 소스(하위 폴더 포함)와 복사하지 않을 소스 아닌 파일
package generate

// mobileCustomFiles is keyed by the path relative to the specs folder.
var mobileCustomFiles = map[string]string{
	"phone/custom/android/Extra.kt":        "package custom\n\nval price = \"\\$5 한글\"\n",
	"phone/custom/android/ui/home/Home.kt": "package custom.ui.home\n\nclass Home\n",
	"phone/custom/android/notes.txt":       "android notes\n",
	"phone/custom/ios/Extra.swift":         "let price = \"\\(5) 한글\"\n",
	"phone/custom/ios/ui/home/Home.swift":  "struct Home {}\n",
	"phone/custom/ios/notes.txt":           "ios notes\n",
}
