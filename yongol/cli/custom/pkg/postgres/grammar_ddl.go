package postgres

import _ "embed"

// GrammarDDL is the DDL SSOT grammar (GRAMMAR_DDL.md, Korean): where the
// *.sql files go, the statements, columns, constraints and annotations
// the parser accepts, and common mistakes. `yongl ddl grammar` prints it.
//
//go:embed GRAMMAR_DDL.md
var GrammarDDL string
