//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what columnValue — DDL 열 형별 결과 값 꼴, 배열은 array, numeric·bytea·json·시간·간격·기타는 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestColumnValue(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE kinds (
  i2 smallint NOT NULL, i4 integer NOT NULL, i8 bigint NOT NULL, f4 real NOT NULL, f8 double precision NOT NULL,
  n numeric(10,2) NOT NULL, b boolean NOT NULL, s text NOT NULL, v varchar(20) NOT NULL, u uuid NOT NULL,
  d date NOT NULL, ts timestamp NOT NULL, tz timestamptz NOT NULL, by bytea NOT NULL, j json NOT NULL, jb jsonb NOT NULL,
  ia int8[] NOT NULL, na numeric[] NOT NULL, tm time NOT NULL, iv interval NOT NULL, bt bit(3) NOT NULL, ip inet NOT NULL, m mood NOT NULL
);`))
	if !diagnostic.Generable(diags) || len(tables) != 1 {
		t.Fatalf("ddl: %v %d", diags, len(tables))
	}
	want := map[string]valueKind{
		"i2": valueInteger, "i4": valueInteger, "i8": valueInteger,
		"f4": valueNumber, "f8": valueNumber, "b": valueBool,
		"s": valueString, "v": valueString, "u": valueString,
		"d": valueString, "ts": valueString, "tz": valueString,
		"ia": valueArray, "na": valueArray,
		"n": valueUnknown, "by": valueUnknown, "j": valueUnknown, "jb": valueUnknown,
		"tm": valueUnknown, "iv": valueUnknown, "bt": valueUnknown, "ip": valueUnknown, "m": valueUnknown,
	}
	if len(tables[0].Columns) != len(want) {
		t.Fatalf("columns: %d", len(tables[0].Columns))
	}
	for _, c := range tables[0].Columns {
		if got := columnValue(c); got != want[c.Name] {
			t.Errorf("columnValue(%s %s) = %q, want %q", c.Name, c.RawType, got, want[c.Name])
		}
	}
}
