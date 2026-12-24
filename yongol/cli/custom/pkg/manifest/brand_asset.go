//ff:type feature=manifest type=model
//ff:what brandAsset — metadata의 브랜드 경로 하나(키 경로, 적힌 경로, 허용 확장자. 폴더는 확장자 없음)
package manifest

// brandAsset is one brand path of metadata: its key path, the declared
// specs-relative path and the extensions it accepts (none for a folder).
type brandAsset struct {
	Key  string
	Path string
	Exts []string
}
