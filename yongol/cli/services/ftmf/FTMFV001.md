# FTMFV-001

backend.rate_limit key is not the op of any features catalog, so the generated backend limits nothing for it

## tangdown:주제

- 이 문서는 `ftmf` 의 `FTMFV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTMFV001 operation absent from catalog` 는 {value: 맥락["rateLimitKey"], list: 맥락["operationIDs"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다

## tangdown:사안

- `FTMFV-001` 의 경우에
  1. `FTMFV001 operation absent from catalog` 는 일반 규칙이다
