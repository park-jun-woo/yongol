// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package hurl

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead          = "HUP-001" // a .hurl file or the tests directory cannot be read, or the .hurl file is not valid UTF-8
	CodeSyntax        = "HUP-002" // .hurl file has a syntax error the Hurl 6.0.0 grammar rejects (parsing stops at the first one)
	CodeIgnoredInput  = "HUP-003" // .hurl file has text Hurl 6.0.0 silently ignores (extra words in {{...}}, a repeated section, ...)
	CodeFeatureFile   = "HUP-004" // a Gherkin .feature file sits under the tests directory, where only .hurl files are read
	CodeNoTests       = "HUL-001" // the tests directory exists but holds no .hurl file
	CodeUnusedCapture = "HUL-002" // a [Captures] variable is never used later in the same .hurl file
)
