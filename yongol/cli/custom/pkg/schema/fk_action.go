package schema

// Foreign key referential actions (ForeignKey.OnDelete, ForeignKey.OnUpdate).
const (
	FKNoAction   = "no action" // default when the clause is omitted
	FKRestrict   = "restrict"
	FKCascade    = "cascade"
	FKSetNull    = "set null"
	FKSetDefault = "set default"
)
