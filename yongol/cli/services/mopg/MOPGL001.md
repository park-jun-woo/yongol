# MOPGL-001

model query's result * (or t.*, sqlc.embed(t)) takes in @sensitive columns of a DDL table without -- +allow-sensitive

## tango:Subject

- this document is `MOPGL001` of `mopg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `MOPGL-001 sensitiveCount above 0` uses `expression`.`IsGreaterThan` with {value: ctx["sensitiveCount"], target: 0}
- `MOPGL-001 allowSensitive` uses `expression`.`IsTrue` with {value: ctx["allowSensitive"]}
- `MOPGL-001 cte` uses `expression`.`IsTrue` with {value: ctx["cte"]}
- `MOPGL-001 not star` uses `expression`.`IsNotTrue` with {value: ctx["star"]}
- `MOPGL-001 not tableFound` uses `expression`.`IsNotTrue` with {value: ctx["tableFound"]}

## tango:Cases

- in case of `MOPGL-001`
  1. `MOPGL-001 sensitiveCount above 0` is a general rule
  2. `MOPGL-001 allowSensitive` is an except rule
  3. `MOPGL-001 cte` is an except rule
  4. `MOPGL-001 not star` is an except rule
  5. `MOPGL-001 not tableFound` is an except rule
  6. don't `MOPGL-001 sensitiveCount above 0` when `MOPGL-001 allowSensitive`
  7. don't `MOPGL-001 sensitiveCount above 0` when `MOPGL-001 cte`
  8. don't `MOPGL-001 sensitiveCount above 0` when `MOPGL-001 not star`
  9. don't `MOPGL-001 sensitiveCount above 0` when `MOPGL-001 not tableFound`
