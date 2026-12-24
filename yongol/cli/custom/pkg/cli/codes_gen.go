// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package cli

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeUnknownCommand = "YGC-001" // yongl command line names an unknown SSOT, or a command that SSOT does not have
	CodeArguments      = "YGC-002" // yongl command got the wrong number of arguments, or a flag it does not know or cannot read
	CodeUnknownCode    = "YGC-003" // yongl explain was given a CODE that no SSOT, cross check, user code (TS) nor yongl itself defines
)
