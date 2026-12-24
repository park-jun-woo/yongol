//ff:type feature=manifest type=model
//ff:what FileBackend — 파일 저장소 구현 선택(s3 | local)
package manifest

// FileBackend is the file block.
type FileBackend struct {
	Backend string      `yaml:"backend"` // s3 | local
	S3      *S3         `yaml:"s3"`
	Local   *LocalFiles `yaml:"local"`
}
