# MOPGL-001

model query's result * (or t.*, sqlc.embed(t)) takes in @sensitive columns of a DDL table without -- +allow-sensitive

## tangdown:주제

- 이 문서는 `mopg` 의 `MOPGL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `MOPGL-001 sensitiveCount above 0` 은 {value: 맥락["sensitiveCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `MOPGL-001 allowSensitive` 는 {value: 맥락["allowSensitive"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `MOPGL-001 cte` 는 {value: 맥락["cte"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `MOPGL-001 not star` 는 {value: 맥락["star"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `MOPGL-001 not tableFound` 는 {value: 맥락["tableFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `MOPGL-001` 의 경우에
  1. `MOPGL-001 sensitiveCount above 0` 은 일반 규칙이다
  2. `MOPGL-001 allowSensitive` 는 예외 규칙이다
  3. `MOPGL-001 cte` 는 예외 규칙이다
  4. `MOPGL-001 not star` 는 예외 규칙이다
  5. `MOPGL-001 not tableFound` 는 예외 규칙이다
  6. `MOPGL-001 allowSensitive` 면 `MOPGL-001 sensitiveCount above 0` 무효다
  7. `MOPGL-001 cte` 면 `MOPGL-001 sensitiveCount above 0` 무효다
  8. `MOPGL-001 not star` 면 `MOPGL-001 sensitiveCount above 0` 무효다
  9. `MOPGL-001 not tableFound` 면 `MOPGL-001 sensitiveCount above 0` 무효다
