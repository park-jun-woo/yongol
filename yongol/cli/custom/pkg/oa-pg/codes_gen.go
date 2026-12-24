// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package oapg

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeOAPGV001 = "OAPGV-001" // OpenAPI schema property's type/format does not match the DDL column it names (TIMESTAMPTZ string/date-time, DATE string/date, UUID string/uuid, BIGINT integer/int64, ...)
	CodeOAPGV002 = "OAPGV-002" // request body schema leaves a property optional whose column is NOT NULL without a DEFAULT (the INSERT fails)
	CodeOAPGV003 = "OAPGV-003" // property of a table-named OpenAPI schema is no column of that table
	CodeOAPGV004 = "OAPGV-004" // string property of a VARCHAR(n)/CHAR(n) column declares no maxLength or one above n
	CodeOAPGV005 = "OAPGV-005" // property of a CHECK (col IN (...)) column declares no enum, or an enum with other values
	CodeOAPGV006 = "OAPGV-006" // one entity is returned by success responses in different shapes ($ref vs inline, or different inline keys)
	CodeOAPGV007 = "OAPGV-007" // property declares an enum but its column has no CHECK (col IN (...))
	CodeOAPGL001 = "OAPGL-001" // success response returns an entity inline instead of a $ref to its schema
	CodeOAPGL002 = "OAPGL-002" // column of a table is no property of the OpenAPI schema that names the table
)
