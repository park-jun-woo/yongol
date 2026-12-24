//ff:type feature=manifest type=model
//ff:what Authz — 인가 패키지 경로
package manifest

// Authz is the authz block.
type Authz struct {
	Package string `yaml:"package"` // default github.com/park-jun-woo/ssac/pkg/authz
}
