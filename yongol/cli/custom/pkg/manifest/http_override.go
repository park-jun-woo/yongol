//ff:type feature=manifest type=model
//ff:what HTTPOverride — operationId 하나의 크기 한도 재정의
package manifest

// HTTPOverride relaxes the size limits of one operation.
type HTTPOverride struct {
	BodyLimit      string `yaml:"body_limit"`
	MultipartLimit string `yaml:"multipart_limit"`
}
