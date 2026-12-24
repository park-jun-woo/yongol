//ff:type feature=manifest type=model
//ff:what S3 — S3 버킷과 리전
package manifest

// S3 is file.s3.
type S3 struct {
	Bucket string `yaml:"bucket"`
	Region string `yaml:"region"`
}
