//ff:func feature=cli type=test control=sequence
//ff:what TestAuditDatabases — DB·테이블·열을 정렬하고 선언이 없으면 nil, 테이블이 없으면 빈 목록, 위험한 이름은 거부한다
package cli

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestAuditDatabases(t *testing.T) {
	if got, err := auditDatabases(&yongol.Fullstack{}); got != nil || err != nil {
		t.Errorf("no database: %v %v", got, err)
	}
	fs := &yongol.Fullstack{Databases: map[string]*yongol.Database{
		"main": {Tables: []schema.Table{
			{Schema: "public", Name: "users", Columns: []schema.Column{
				{Name: "name", RawType: "varchar(20)", HasDefault: true, Default: "'secret'"},
				{Name: "id", RawType: "int8", NotNull: true},
			}},
			{Schema: "public", Name: "logs"},
			{Schema: "app", Name: "z"},
		}},
		"empty": {},
	}}
	got, err := auditDatabases(fs)
	want := []auditDatabase{
		{Name: "empty", Tables: []auditTable{}},
		{Name: "main", Tables: []auditTable{
			{Schema: "app", Name: "z", Columns: []auditColumn{}},
			{Schema: "public", Name: "logs", Columns: []auditColumn{}},
			{Schema: "public", Name: "users", Columns: []auditColumn{{Name: "id", Type: "int8"}, {Name: "name", Type: "varchar(20)", Nullable: true}}},
		}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v %v, want %+v", got, err, want)
	}
	if fs.Databases["main"].Tables[0].Name != "users" || fs.Databases["main"].Tables[0].Columns[0].Name != "name" {
		t.Error("sorting changed the parsed specs")
	}
	fs.Databases["main"].Tables[0].Columns[0].Name = "a\nb"
	if _, err := auditDatabases(fs); err == nil {
		t.Error("unsafe column name accepted")
	}
}
