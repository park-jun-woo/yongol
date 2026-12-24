// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package tgmo

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeTGMOV001 = "TGMOV-001" // yongol/model do calls a function that is the name of no model query of any database
	CodeTGMOV002 = "TGMOV-002" // yongol/model do passes an argument that matches no parameter of the query
	CodeTGMOV003 = "TGMOV-003" // yongol/model do supplies no argument for a parameter of the query
	CodeTGMOV004 = "TGMOV-004" // yongol/model do on a one-parameter query passes other than exactly one argument
	CodeTGMOV005 = "TGMOV-005" // yongol/model do writes an output of a :exec query, which returns nothing
	CodeTGMOV006 = "TGMOV-006" // flow document reads 맥락[key][field] where key holds a model query result that has no column field
	CodeTGMOV007 = "TGMOV-007" // yongol/model do has no output, so the result of its query is dropped
	CodeTGMOV009 = "TGMOV-009" // result of a :one or :execrows yongol/model do is judged by no later rejection
	CodeTGMOV010 = "TGMOV-010" // yongol/model do passes an argument whose value kind does not fit the kind of the query parameter
	CodeTGMOV011 = "TGMOV-011" // flow document judges transition "A → B" of a resource table, but a yongol/model do sets that table's state column to a string literal other than B
	CodeTGMOV012 = "TGMOV-012" // a do of yongol/mfa is called, but a model query that package runs is missing or has another kind, other parameters or another result
	CodeTGMOL001 = "TGMOL-001" // a yongol/model do's UPDATE sets a resource table's state column, but the flow document judges no transition case of that table
)
