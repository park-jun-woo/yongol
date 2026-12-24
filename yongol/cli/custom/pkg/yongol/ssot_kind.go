//ff:type feature=orchestrator type=model
//ff:what SSOT 종류를 나타내는 열거 타입(SSOT 10개)
package yongol

// SSOTKind identifies one of the eleven SSOTs of a yongol project
// (pkg/README.md). Legacy kinds (SSaC, States, Policy, Func, Design) are
// gone: TANGDOWN replaces SSaC, Rego and stateDiagram, style.css replaces
// DESIGN.md, and the func spec tree is dropped (the TANGDOWN host function
// Registry takes it over).
type SSOTKind string

const (
	KindFeatures SSOTKind = "Features"
	KindManifest SSOTKind = "Manifest"
	KindHurl     SSOTKind = "Hurl"
	KindStyle    SSOTKind = "Style"
	KindSTML     SSOTKind = "STML"
	KindOpenCLI  SSOTKind = "OpenCLI"
	KindOpenAPI  SSOTKind = "OpenAPI"
	KindAsyncAPI SSOTKind = "AsyncAPI"
	KindTANGDOWN SSOTKind = "TANGDOWN"
	KindDDL      SSOTKind = "DDL"
	KindModels   SSOTKind = "Models"
)
