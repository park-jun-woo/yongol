# Login

Legacy `service/auth/Login.ssac` (`@verify-password` + `auth.IssueToken`). Password check and token issue are tangstd `auth` `VerifyPassword` (rule) and `IssueToken` (do).

## tangdown:Subject
- this document is `Login` of `auth`

## tangdown:See
- see `모델` from `yongol/model`
- see `인증` from `tangstd/auth`
- see `error` from `tangstd/errors`
- see `response` from `tangstd/response`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `사용자 있음` uses `expression`.`IsNotEmpty` with {value: ctx["users"]}
- `비밀번호 맞음` uses `인증`.`VerifyPassword` with {password-hash: ctx["users"]["password-hash"], password: ctx["request"]["password"]}

## tangdown:Cases
- in case of `계정 확인`
  1. `사용자 있음` is a general rule
- in case of `비밀번호 확인`
  1. `비밀번호 맞음` is a general rule

## tangdown:Provides
- provides `Login`
  1. do `모델`.`UserFindByEmail` with {email: ctx["request"]["email"]} into {result: ctx["users"]}
  2. do `error`.`Response` with {code: 401, message: "Invalid email or password"} unless `계정 확인`
  3. do `error`.`Response` with {code: 401, message: "Invalid email or password"} unless `비밀번호 확인`
  4. do `인증`.`IssueToken` with {claims: {id: ctx["users"]["id"], email: ctx["users"]["email"], role: ctx["users"]["role"], org-id: ctx["users"]["org-id"]}} into {access-token: ctx["token"]}
  5. do `response`.`JSON` with {access-token: ctx["token"]}
