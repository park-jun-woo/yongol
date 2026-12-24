//ff:type feature=tangdown type=model
//ff:what builtins — yongol 내장 host 패키지 경로(yongol/model·yongol/serve·yongol/async·yongol/apikey, GRAMMAR.md)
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

// PathAsync is the reference path of the yongol built-in host package of
// an app's AsyncAPI document of ws or wss: one do per send operation, and
// in a client Frames, which gives the functions its frames pass through.
// Every app has its own; an app without such a document has none.
const PathAsync = "yongol/async"

// PathAPIKey is the reference path of the yongol built-in host package
// that makes API keys: the do New. Only a project with
// backend.auth.api_key and a server has it.
const PathAPIKey = "yongol/apikey"

// PathOIDC is the reference path of the yongol built-in host package of
// sign-in with an OpenID Connect provider: the dos Start and Finish. Only
// a project with manifest backend.auth.oidc has it.
const PathOIDC = "yongol/oidc"

// PathMFA is the reference path of the yongol built-in host package of
// two-factor login: the dos of the TOTP flow with the policy of
// backend.auth.mfa. Only a project that turns it on has it (manifest
// Effective.MFA).
const PathMFA = "yongol/mfa"
