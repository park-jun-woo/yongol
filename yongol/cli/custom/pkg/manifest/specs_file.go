//ff:type feature=manifest type=model
//ff:what specsFile — manifest가 specs 기준 경로로 가리키는 파일 하나(키 경로와 적힌 경로)
package manifest

// specsFile is one file the manifest names by a specs-relative path: the
// key path it is written at and the declared value.
type specsFile struct {
	Key  string
	Path string
}
