//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what resolveDatabases — 선언 없으면 default 하나, 선언하면 이름별 기본 방언·폴더
package manifest

import "testing"

func TestResolveDatabases(t *testing.T) {
	for _, in := range []map[string]*Database{nil, {}} {
		got := resolveDatabases(in)
		want := EffectiveDatabase{Name: "default", Dialect: "postgres", Dir: "db"}
		if len(got) != 1 || got["default"] != want {
			t.Errorf("undeclared: %+v", got)
		}
	}
	got := resolveDatabases(map[string]*Database{
		"default":   nil,
		"analytics": {},
		"audit":     {Dialect: "mysql", Dir: "sql/audit"},
	})
	if len(got) != 3 {
		t.Fatalf("declared: %+v", got)
	}
	if got["default"] != (EffectiveDatabase{Name: "default", Dialect: "postgres", Dir: "db"}) {
		t.Errorf("default: %+v", got["default"])
	}
	if got["analytics"] != (EffectiveDatabase{Name: "analytics", Dialect: "postgres", Dir: "db/analytics"}) {
		t.Errorf("analytics: %+v", got["analytics"])
	}
	if got["audit"] != (EffectiveDatabase{Name: "audit", Dialect: "mysql", Dir: "sql/audit"}) {
		t.Errorf("audit: %+v", got["audit"])
	}
}
