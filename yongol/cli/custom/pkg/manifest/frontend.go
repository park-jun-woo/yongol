//ff:type feature=manifest type=model
//ff:what Frontend — 프런트엔드 대상·공용 style.css 경로·인증 토큰 결정·컴포넌트가 쓰는 npm 패키지
package manifest

// Frontend is the frontend block. Enabled is required (MFV-058): false
// means a backend-only project (frontendOff), true needs Lang and
// Framework (MFV-059). Every visual decision
// lives in the style.css Style names (pkg/style), not in the manifest.
type Frontend struct {
	Enabled       *bool         `yaml:"enabled"`
	Lang          string        `yaml:"lang"`
	Framework     string        `yaml:"framework"`
	Bundler       string        `yaml:"bundler"`
	Name          string        `yaml:"name"`
	Auth          *FrontendAuth `yaml:"auth"`
	DefaultLayout string        `yaml:"defaultLayout"`
	Index         string        `yaml:"index"` // STML page name the "/" route redirects to
	// Packages are the npm packages the component .tsx files import:
	// name -> version range, merged into the generated package.json
	// dependencies. The version is written here once for the project.
	Packages map[string]string `yaml:"packages"`
}
