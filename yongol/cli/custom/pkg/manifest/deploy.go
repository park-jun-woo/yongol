//ff:type feature=manifest type=model
//ff:what Deploy — 배포 이미지와 도메인
package manifest

// Deploy is the deploy block.
type Deploy struct {
	Image  string `yaml:"image"`
	Domain string `yaml:"domain"`
}
