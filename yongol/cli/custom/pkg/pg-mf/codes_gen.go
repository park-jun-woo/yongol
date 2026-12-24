// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package pgmf

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodePGMFV001 = "PGMFV-001" // backend.auth.user_table names no DDL table of any database
	CodePGMFV002 = "PGMFV-002" // claim key of backend.auth.claims is no column of the user_table
	CodePGMFV003 = "PGMFV-003" // claim type does not fit the type of its user_table column (uuid UUID, string TEXT/VARCHAR, int64 BIGINT, int32 INTEGER, bool BOOLEAN, []string TEXT[])
	CodePGMFV004 = "PGMFV-004" // role of the root roles is not allowed by the CHECK (col IN (...)) of the role claim's user_table column
	CodePGMFV005 = "PGMFV-005" // backend.auth.api_key.table is no DDL table of the database of the user_table, or that database has no sqlc.yaml
	CodePGMFV006 = "PGMFV-006" // a column of the API key table (backend.auth.api_key.table) is missing or does not fit
)
