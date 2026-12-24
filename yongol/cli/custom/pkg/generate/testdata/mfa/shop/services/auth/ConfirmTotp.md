# 인증 앱 등록 확인

## tangdown:주제
- 이 문서는 `auth` 의 `ConfirmTotp` 이다

## tangdown:참조
- `mfa` 는 `yongol/mfa` 에서 참조한다
- `모델` 은 `yongol/model` 에서 참조한다
- `인증` 은 `tangstd/auth` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `ConfirmTotp 사용자 있음` 은 {value: 맥락["users"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `ConfirmTotp 코드 틀림` 은 {value: 맥락["mfa"]["failed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안
- `ConfirmTotp 계정 확인` 의 경우에
  1. `ConfirmTotp 사용자 있음` 은 일반 규칙이다
- `ConfirmTotp 실패` 의 경우에
  1. `ConfirmTotp 코드 틀림` 은 일반 규칙이다

## tangdown:업무
- `ConfirmTotp` 을 한다면
  1. `current-claim` 은 필수다
  2. {id: 맥락["current-claim"]["id"]} 로 `모델`.`UserFindByID` 해서 {result: 맥락["users"]} 에 쓴다
  3. `ConfirmTotp 계정 확인` 이 아니면 {code: 401, message: "Invalid code"} 로 `error`.`Response` 한다
  4. {claims: {id: 맥락["users"]["id"], email: 맥락["users"]["email"], role: 맥락["users"]["role"]}, code: 맥락["request"]["code"]} 로 `mfa`.`Confirm` 해서 {failed: 맥락["mfa"]["failed"], backup-codes: 맥락["mfa"]["backup-codes"], claims: 맥락["mfa"]["claims"]} 에 쓴다
  5. `ConfirmTotp 실패` 면 {code: 400, message: "Invalid code"} 로 `error`.`Response` 한다
  6. {claims: 맥락["mfa"]["claims"]} 로 `인증`.`IssueToken` 해서 {access-token: 맥락["token"]} 에 쓴다
  7. {claims: 맥락["mfa"]["claims"]} 로 `인증`.`RefreshToken` 해서 {refresh-token: 맥락["refresh"]} 에 쓴다
  8. {backup-codes: 맥락["mfa"]["backup-codes"], access-token: 맥락["token"], refresh-token: 맥락["refresh"]} 로 `response`.`JSON` 한다
