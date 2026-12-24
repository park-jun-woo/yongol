# 토큰 바꾸기

## tangdown:주제
- 이 문서는 `auth` 의 `Refresh` 이다

## tangdown:참조
- `인증` 은 `tangstd/auth` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다

## tangdown:업무
- `Refresh` 을 한다면
  1. {refresh-token: 맥락["request"]["refresh-token"]} 로 `인증`.`RefreshRotate` 해서 {access-token: 맥락["token"], refresh-token: 맥락["refresh"]} 에 쓴다
  2. {access-token: 맥락["token"], refresh-token: 맥락["refresh"]} 로 `response`.`JSON` 한다
