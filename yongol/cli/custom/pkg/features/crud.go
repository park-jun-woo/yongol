//ff:type feature=features type=model
//ff:what CRUD — 테이블 하나에 하는 일의 글자 조합(C R U D 순서, 중복 없음, 예: "CR")
package features

// CRUD is the set of things an operation does to one table, written as
// letters in C, R, U, D order without repeats ("C", "RU", "CRUD").
// C is create (INSERT), R read (SELECT), U update (UPDATE), D delete.
type CRUD string
