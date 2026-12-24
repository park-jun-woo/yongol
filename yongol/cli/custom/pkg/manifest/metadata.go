//ff:type feature=manifest type=model
//ff:what Metadata — 프로젝트 이름·설명과 브랜드 자산(표시 이름, 로고, 사이즈별 이미지 폴더)
package manifest

// Metadata names the project and holds its brand assets. Name is the
// machine name (generated code, 2FA issuer, service.name); Title is the
// name people see (<title>, og:title, the web app manifest name), Name
// when empty. Logo is the logo image and Images an optional folder of
// ready-made brand images under the fixed names of BrandImages; both are
// relative to the specs root (the folder holding manifest.yaml), like
// every other path the manifest declares. The generator copies every
// image the folder holds and derives the others from Logo.
type Metadata struct {
	Name        string `yaml:"name"`
	Version     string `yaml:"version,omitempty"` // Required project version, also used for inherited OpenCLI commands.
	Description string `yaml:"description"`
	Title       string `yaml:"title"`
	Logo        string `yaml:"logo"`
	Images      string `yaml:"images"`
}
