# 로그인

## tangdown:주제
- 이 문서는 `auth` 의 `Login` 이다

## tangdown:참조
- `mfa` 는 `yongol/mfa` 에서 참조한다
- `모델` 은 `yongol/model` 에서 참조한다
- `인증` 은 `tangstd/auth` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `Login 사용자 있음` 은 {value: 맥락["users"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `Login 비밀번호 맞음` 은 {password-hash: 맥락["users"]["password-hash"], password: 맥락["request"]["password"]} 을 기준으로 하는 `인증`.`VerifyPassword` 쓰는 규칙이다
- `Login 바로 통과` 은 {value: 맥락["next"]["next"], target: "access"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다

## tangdown:사안
- `Login 비밀번호 확인` 의 경우에
  1. `Login 비밀번호 맞음` 은 일반 규칙이다
- `Login 한 단계` 의 경우에
  1. `Login 바로 통과` 은 일반 규칙이다

## tangdown:업무
- `Login` 을 한다면
  1. {email: 맥락["request"]["email"]} 로 `모델`.`UserFindByEmail` 해서 {result: 맥락["users"]} 에 쓴다
  2. `Login 비밀번호 확인` 이 아니면 {code: 401, message: "Invalid email or password"} 로 `error`.`Response` 한다
  3. {claims: {id: 맥락["users"]["id"], email: 맥락["users"]["email"], role: 맥락["users"]["role"]}} 로 `mfa`.`Next` 해서 {next: 맥락["next"]["next"], token: 맥락["next"]["token"]} 에 쓴다
  4. `Login 한 단계` 면 {claims: {id: 맥락["users"]["id"], email: 맥락["users"]["email"], role: 맥락["users"]["role"]}} 로 `인증`.`IssueToken` 해서 {access-token: 맥락["next"]["token"]} 에 쓴다
  5. {next: 맥락["next"]["next"], token: 맥락["next"]["token"]} 로 `response`.`JSON` 한다
