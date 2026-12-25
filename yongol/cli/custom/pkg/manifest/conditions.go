//ff:type feature=manifest type=model
//ff:what Conditions — 면제 조건의 참·거짓
package manifest

// Conditions are the truth values of the exemption conditions.
type Conditions struct {
	OpenCLI  bool // no OpenAPI contract declared
	NoCookie bool
	Cookie   bool
	Proxy    bool
	MFAOff   bool
	CORSOff  bool
	TraceOff bool
	FrontOff bool
	Tongmun  bool // backend.auth.type is tongmun
}
