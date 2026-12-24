# 일 거두기

## tangdown:주제
- 이 문서는 `job` 의 `Cancel` 이다

## tangdown:참조
- `메시지` 는 `yongol/async` 에서 참조한다
- `연결` 은 `consumer/pkg/link` 에서 참조한다

## tangdown:업무
- `Cancel` 을 한다면
  1. {payload: {id: 맥락["request"]["id"]}} 로 `메시지`.`Ack` 해서 {frame: 맥락["frame"]} 에 쓴다
  2. {frame: 맥락["frame"]} 으로 `연결`.`Write` 한다
