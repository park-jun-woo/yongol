# 2단계 인증 끄기

## tangdown:주제
- 이 문서는 `auth` 의 `DisableTotp` 이다

## tangdown:참조
- `mfa` 는 `yongol/mfa` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `DisableTotp 코드 틀림` 은 {value: 맥락["mfa"]["failed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안
- `DisableTotp 실패` 의 경우에
  1. `DisableTotp 코드 틀림` 은 일반 규칙이다

## tangdown:업무
- `DisableTotp` 을 한다면
  1. `current-claim` 은 필수다
  2. {claims: 맥락["current-claim"], code: 맥락["request"]["code"]} 로 `mfa`.`Verify` 해서 {failed: 맥락["mfa"]["failed"]} 에 쓴다
  3. `DisableTotp 실패` 면 {code: 401, message: "Invalid code"} 로 `error`.`Response` 한다
  4. {claims: 맥락["current-claim"]} 로 `mfa`.`Disable` 한다
  5. `response`.`NoContent` 한다
