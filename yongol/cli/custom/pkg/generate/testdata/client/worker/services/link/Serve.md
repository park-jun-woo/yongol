# 중개자에 붙어 있기

## tangdown:주제
- 이 문서는 `link` 의 `Serve` 이다

## tangdown:참조
- `메시지` 는 `yongol/async` 에서 참조한다
- `연결` 은 `consumer/pkg/link` 에서 참조한다

## tangdown:업무
- `Serve` 를 한다면
  1. {address: "/ws"} 로 `메시지`.`Frames` 해서 {receive: 맥락["receive"], send: 맥락["send"]} 에 쓴다
  2. {receive: 맥락["receive"], send: 맥락["send"]} 로 `연결`.`Serve` 한다
