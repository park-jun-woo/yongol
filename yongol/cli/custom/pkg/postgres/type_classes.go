package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// typeClasses maps canonical PostgreSQL type names to their neutral
// classification (before modifiers and array dimensions). A name missing
// here classifies as schema.KindOther. README.md documents this table.
var typeClasses = map[string]schema.Type{
	"int2":        {Kind: schema.KindInteger, Bits: 16},
	"int4":        {Kind: schema.KindInteger, Bits: 32},
	"int8":        {Kind: schema.KindInteger, Bits: 64},
	"serial2":     {Kind: schema.KindInteger, Bits: 16},
	"serial4":     {Kind: schema.KindInteger, Bits: 32},
	"serial8":     {Kind: schema.KindInteger, Bits: 64},
	"numeric":     {Kind: schema.KindDecimal},
	"float4":      {Kind: schema.KindFloat, Bits: 32},
	"float8":      {Kind: schema.KindFloat, Bits: 64},
	"bool":        {Kind: schema.KindBoolean},
	"text":        {Kind: schema.KindString},
	"varchar":     {Kind: schema.KindString},
	"bpchar":      {Kind: schema.KindString},
	"citext":      {Kind: schema.KindString},
	"bytea":       {Kind: schema.KindBytes},
	"bit":         {Kind: schema.KindBit},
	"varbit":      {Kind: schema.KindBit},
	"date":        {Kind: schema.KindDate},
	"time":        {Kind: schema.KindTime},
	"timetz":      {Kind: schema.KindTime, TimeZone: true},
	"timestamp":   {Kind: schema.KindTimestamp},
	"timestamptz": {Kind: schema.KindTimestamp, TimeZone: true},
	"interval":    {Kind: schema.KindInterval},
	"json":        {Kind: schema.KindJSON},
	"jsonb":       {Kind: schema.KindJSON},
	"uuid":        {Kind: schema.KindUUID},
}
