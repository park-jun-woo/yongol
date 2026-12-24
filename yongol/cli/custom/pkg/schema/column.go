//ff:type feature=schema type=model
//ff:what Column — 한 열의 이름·중립 타입·원문 타입·NULL 여부·identity·기본값·주석 표시
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Column is one column definition.
type Column struct {
	Name    string
	Pos     diagnostic.Pos // the column name token
	Type    Type           // dialect-neutral classification
	RawType string         // the dialect's canonical spelling of the declared type, e.g. "varchar(255)", "int8", "text[]"

	// NotNull is true when the column cannot hold NULL: a NOT NULL
	// constraint, membership in the PRIMARY KEY, an identity column, or a
	// type that implies it (PostgreSQL serial). It is decided from parsed
	// constraint nodes only: CHECK (x IS NOT NULL) does not set it.
	NotNull bool

	Identity string // "", IdentityAlways or IdentityByDefault

	// HasDefault is true when a DEFAULT clause is present, whatever its
	// expression: '', 0, false and now() all count. Default is that
	// expression's source text as written (e.g. "''", "0", "NOW()").
	HasDefault bool
	Default    string

	// Column annotations: a `-- @tag` comment trailing the column, or on
	// its own line(s) directly above it.
	Nullable    bool   // @nullable
	Sensitive   bool   // @sensitive
	NoSensitive bool   // @nosensitive
	Archived    bool   // @archived
	RenameFrom  string // @rename from=<old>: previous column name
	CastUsing   string // @cast using=<expr>
	Backfill    string // @backfill default=<value>
}
