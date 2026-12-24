package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// textCastTypes are the catalog names of the character types a time value
// must not be cast to before it is written (MOV-005).
var textCastTypes = map[string]bool{"text": true, "varchar": true, "bpchar": true, "char": true}

// timeCastTypes are the catalog names of the time types a time value may
// pass through before the text cast (NOW()::TIMESTAMP::TEXT).
var timeCastTypes = map[string]bool{"timestamptz": true, "timestamp": true, "date": true, "time": true, "timetz": true}

// timeFuncs are the functions that return the current time.
var timeFuncs = map[string]bool{"now": true, "clock_timestamp": true, "statement_timestamp": true, "transaction_timestamp": true}

// timeValueOps are the SQL value functions that give the current time
// (CURRENT_USER and the like are not times).
var timeValueOps = map[pg.SQLValueFunctionOp]bool{
	pg.SQLValueFunctionOp_SVFOP_CURRENT_DATE:        true,
	pg.SQLValueFunctionOp_SVFOP_CURRENT_TIME:        true,
	pg.SQLValueFunctionOp_SVFOP_CURRENT_TIME_N:      true,
	pg.SQLValueFunctionOp_SVFOP_CURRENT_TIMESTAMP:   true,
	pg.SQLValueFunctionOp_SVFOP_CURRENT_TIMESTAMP_N: true,
	pg.SQLValueFunctionOp_SVFOP_LOCALTIME:           true,
	pg.SQLValueFunctionOp_SVFOP_LOCALTIME_N:         true,
	pg.SQLValueFunctionOp_SVFOP_LOCALTIMESTAMP:      true,
	pg.SQLValueFunctionOp_SVFOP_LOCALTIMESTAMP_N:    true,
}
