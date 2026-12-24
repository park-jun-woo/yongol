//ff:type feature=features type=model
//ff:what Mode — op path를 읽는 방식(기존 openapi: 모두 HTTP, 기존 opencli: 모두 명령, 복합: 꼴로 가른다)
package features

// Mode says how the paths of a catalog are read. It comes from the
// contracts manifest.yaml declares (backend.controller), not from the
// catalog: yongol.PathMode derives it.
type Mode int

const (
	ModeHTTP  Mode = iota // openapi alone (the default): every path is an HTTP route
	ModeCLI               // opencli alone: every path is a command line
	ModeMixed             // several contracts, or asyncapi: the form of each path says its door (doorOf)
)
