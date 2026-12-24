package postgres

// typeAliases maps type names that the PostgreSQL grammar leaves as plain
// identifiers to their catalog names. Keyword spellings (BIGINT, INTEGER,
// DOUBLE PRECISION, CHARACTER VARYING, TIMESTAMP WITH TIME ZONE, ...) are
// already resolved to catalog names by the grammar itself.
var typeAliases = map[string]string{
	"smallserial": "serial2",
	"serial":      "serial4",
	"bigserial":   "serial8",
}

// serialTypes are the serial pseudo-types: an integer column with an
// implicit sequence default and NOT NULL.
var serialTypes = map[string]struct{}{
	"serial2": {},
	"serial4": {},
	"serial8": {},
}
