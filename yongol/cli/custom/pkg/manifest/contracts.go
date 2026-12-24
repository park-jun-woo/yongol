package manifest

// The names backend.controller takes (Effective.Controllers).
const (
	ControllerOpenAPI  = "openapi"
	ControllerOpenCLI  = "opencli"
	ControllerAsyncAPI = "asyncapi"
)

// contracts is the one table of the contract kinds, in the order
// Effective.Controllers keeps: every rule and default about "which
// contracts are there" reads it.
var contracts = []contract{
	{Kind: ControllerOpenAPI, File: AppOpenAPI},
	{Kind: ControllerOpenCLI, File: AppOpenCLI},
	{Kind: ControllerAsyncAPI, File: AppAsyncAPI},
}
