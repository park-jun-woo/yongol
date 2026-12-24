//ff:type feature=manifest type=model
//ff:what Theme — shadcn 의미 색 토큰
package manifest

// Theme is frontend.theme: shadcn/ui semantic tokens (any CSS colour).
type Theme struct {
	Primary     string `yaml:"primary"`
	Secondary   string `yaml:"secondary"`
	Accent      string `yaml:"accent"`
	Destructive string `yaml:"destructive"`
	Muted       string `yaml:"muted"`
	Background  string `yaml:"background"`
	Foreground  string `yaml:"foreground"`
	Border      string `yaml:"border"`
	Radius      string `yaml:"radius"`
}
