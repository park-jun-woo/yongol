//ff:type feature=tangdown type=model
//ff:what builtins — yongol 내장 host 패키지 경로(yongol/model·yongol/serve, GRAMMAR.md)
package tangdown

// pathModel is the reference path of the yongol built-in host
// package of the database: do functions named after the Models queries (specs/dbs/*/models),
// any name. Queue, auth and rejection functions are tangstd packages
// referenced by their logical paths tangstd/<pkg> (tangineFuncs).
const pathModel = "yongol/model"

// PathServe is the reference path of the yongol built-in host package of
// the generated servers: the do Run starts them and blocks until the
// process is asked to stop. Only a project whose commands start its
// servers has it (manifest Effective.Serves).
const PathServe = "yongol/serve"
