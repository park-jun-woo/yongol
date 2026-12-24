package postgres

// tagSpecs is the yongol DDL annotation vocabulary: every tag the legacy
// yongol parser or its consumers recognised. A tag outside this table is
// reported, not ignored.
var tagSpecs = map[string]tagSpec{
	"nullable":          {targets: []elemKind{elemColumn}},
	"sensitive":         {targets: []elemKind{elemColumn}},
	"nosensitive":       {targets: []elemKind{elemColumn}},
	"archived":          {targets: []elemKind{elemColumn, elemTable}},
	"func-managed":      {targets: []elemKind{elemTable}},
	"rename":            {targets: []elemKind{elemColumn, elemTable}, required: []string{"from"}, optional: []string{"to"}},
	"cast":              {targets: []elemKind{elemColumn}, required: []string{"using"}},
	"backfill":          {targets: []elemKind{elemColumn}, required: []string{"default"}},
	"data_migration":    {targets: []elemKind{elemTable}, required: []string{"file"}},
	"allow_destructive": {targets: []elemKind{elemTable}},
	"sentinel":          {targets: []elemKind{elemInsert}},
}
