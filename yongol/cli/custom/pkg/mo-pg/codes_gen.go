// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package mopg

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeMOPGV001 = "MOPGV-001" // model query names a table that no CREATE TABLE of its database defines
	CodeMOPGV002 = "MOPGV-002" // model query result column t.col (or an INSERT's RETURNING col) is not a column of that DDL table
	CodeMOPGL001 = "MOPGL-001" // model query's result * (or t.*, sqlc.embed(t)) takes in @sensitive columns of a DDL table without -- +allow-sensitive
	CodeMOPGL002 = "MOPGL-002" // DDL table is not named by any model query of its database
)
