//ff:type feature=features type=model
//ff:what Door — 계약 한 종류가 여는 입구(http는 OpenAPI, cli는 OpenCLI)
package features

// Door is the way in that one kind of contract opens to an op.
type Door string

const (
	DoorHTTP Door = "http" // an OpenAPI operation
	DoorCLI  Door = "cli"  // an OpenCLI command
	DoorWS   Door = "ws"   // a receive operation of an AsyncAPI WebSocket server
)
