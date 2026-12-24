//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what columnTarget — DDL 열 형별 받기 꼴, 배열은 array, 시간·간격·비트·열거형·기타는 모름
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestColumnTarget(t *testing.T) {
	tables, diags := postgres.ParseFile("dbs/main/schema.sql", []byte(`
CREATE TABLE kinds (
  i2 smallint NOT NULL, i4 integer NOT NULL, i8 bigint NOT NULL, f4 real NOT NULL, f8 double precision NOT NULL,
  n numeric(10,2) NOT NULL, b boolean NOT NULL, s text NOT NULL, v varchar(20) NOT NULL, c char(3) NOT NULL, u uuid NOT NULL,
  d date NOT NULL, ts timestamp NOT NULL, tz timestamptz NOT NULL, by bytea NOT NULL, j json NOT NULL, jb jsonb NOT NULL,
  ia int8[] NOT NULL, ta text[] NOT NULL, tm time NOT NULL, iv interval NOT NULL, bt bit(3) NOT NULL, ip inet NOT NULL, m mood NOT NULL
);`))
	if !diagnostic.Generable(diags) || len(tables) != 1 {
		t.Fatalf("ddl: %v %d", diags, len(tables))
	}
	want := map[string]targetKind{
		"i2": targetInteger, "i4": targetInteger, "i8": targetInteger,
		"f4": targetFloat, "f8": targetFloat, "n": targetDecimal, "b": targetBool,
		"s": targetString, "v": targetString, "c": targetString, "u": targetString,
		"d": targetString, "ts": targetString, "tz": targetString,
		"by": targetBytes, "j": targetJSON, "jb": targetJSON,
		"ia": targetArray, "ta": targetArray,
		"tm": targetUnknown, "iv": targetUnknown, "bt": targetUnknown, "ip": targetUnknown, "m": targetUnknown,
	}
	if len(tables[0].Columns) != len(want) {
		t.Fatalf("columns: %d", len(tables[0].Columns))
	}
	for _, c := range tables[0].Columns {
		if got := columnTarget(c); got != want[c.Name] {
			t.Errorf("columnTarget(%s %s) = %q, want %q", c.Name, c.RawType, got, want[c.Name])
		}
	}
}
