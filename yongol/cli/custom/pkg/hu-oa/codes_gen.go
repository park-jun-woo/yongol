// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package huoa

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeHUOAV001 = "HUOAV-001" // Hurl request to {{host}} matches no OpenAPI operation (no route for its path, or no operation for its method)
	CodeHUOAV002 = "HUOAV-002" // Hurl expects a status that the called OpenAPI operation does not declare
	CodeHUOAV003 = "HUOAV-003" // Hurl JSON request body has a top-level key that the operation's request schema does not declare
	CodeHUOAV004 = "HUOAV-004" // Hurl sends no body to an operation whose request body is required, yet expects a 2xx status
	CodeHUOAV005 = "HUOAV-005" // Hurl JSON request body leaves out a property the request schema requires, yet expects a 2xx status
	CodeHUOAV006 = "HUOAV-006" // Hurl jsonpath query reads a field that the expected response schema does not have
	CodeHUOAV007 = "HUOAV-007" // tests/smoke.hurl has no request that calls an OpenAPI operation
	CodeHUOAV008 = "HUOAV-008" // the app has OpenAPI operations and .hurl tests but no tests/smoke.hurl
	CodeHUOAL001 = "HUOAL-001" // OpenAPI operation declares a status that no Hurl request to it expects
	CodeHUOAL002 = "HUOAL-002" // a Hurl request calls a protected operation without a credential and without an earlier sign-in in its file
)
