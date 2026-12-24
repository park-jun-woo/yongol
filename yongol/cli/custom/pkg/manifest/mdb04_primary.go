//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=rule control=sequence
//ff:what mdb04Primary — 데이터베이스가 둘 이상인데 default가 없다
package manifest

// mdb04Primary finds two or more declared databases without "default".
func mdb04Primary(in *input) []Finding {
	ds := in.m.Backend.Databases
	if _, ok := ds["default"]; len(ds) < 2 || ok {
		return nil
	}
	return []Finding{{Path: "backend.databases", Message: "backend.databases declares several databases but none is named \"default\""}}
}
