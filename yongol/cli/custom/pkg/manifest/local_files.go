//ff:type feature=manifest type=model
//ff:what LocalFiles — 로컬 파일 저장소 루트
package manifest

// LocalFiles is file.local.
type LocalFiles struct {
	Root string `yaml:"root"`
}
