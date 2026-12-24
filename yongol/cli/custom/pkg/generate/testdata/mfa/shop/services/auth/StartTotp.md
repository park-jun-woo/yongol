# 인증 앱 등록 시작

## tangdown:주제
- 이 문서는 `auth` 의 `StartTotp` 이다

## tangdown:참조
- `mfa` 는 `yongol/mfa` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `StartTotp 이미 켜짐` 은 {value: 맥락["mfa"]["enabled"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안
- `StartTotp 등록됨` 의 경우에
  1. `StartTotp 이미 켜짐` 은 일반 규칙이다

## tangdown:업무
- `StartTotp` 을 한다면
  1. `current-claim` 은 필수다
  2. {claims: 맥락["current-claim"]} 로 `mfa`.`Start` 해서 {enabled: 맥락["mfa"]["enabled"], secret: 맥락["mfa"]["secret"], otpauth-uri: 맥락["mfa"]["otpauth-uri"]} 에 쓴다
  3. `StartTotp 등록됨` 면 {code: 409, message: "Two-factor authentication is already enabled"} 로 `error`.`Response` 한다
  4. {secret: 맥락["mfa"]["secret"], otpauth-uri: 맥락["mfa"]["otpauth-uri"]} 로 `response`.`JSON` 한다
