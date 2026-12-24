//ff:type feature=postgres type=model
//ff:what source — 파싱할 .sql 파일 하나(경로, 내용, Models면 담긴 feature 폴더 이름)
package postgres

// source is one .sql file to parse. feature is the feature folder a
// Models query file sits in (dbs/<db>/models/<feature>/x.sql); it is ""
// for DDL files and for a query file parsed on its own (ParseQueryFile).
type source struct {
	path    string
	src     []byte
	feature string
}
