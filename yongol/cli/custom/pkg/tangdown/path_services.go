//ff:type feature=tangdown type=model
//ff:what pathServices — 흐름 문서가 자원 문서 패키지(services)를 참조하는 경로 ".."
package tangdown

// pathServices is the reference path of the resource documents from a
// flow document services/<feature>/<Name>.md: the TANGDOWN package of the
// parent directory services, which holds every resource document. tangdown
// resolves it (registry); the profile accepts no other TANGDOWN package path.
const pathServices = ".."
