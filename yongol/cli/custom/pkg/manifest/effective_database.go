//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:type feature=manifest type=model
//ff:what EffectiveDatabase — 기본값을 채운 데이터베이스 하나
package manifest

// EffectiveDatabase is one database after defaults.
type EffectiveDatabase struct {
	Name    string
	Dialect string
	Dir     string
}
